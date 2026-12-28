// framecap: an optional frame-rate cap and frame statistics for Engine's render thread.
//
// Preloaded next to libengine-ui-hook.so (ENGINEX_UI_HOOK="<hook>:<this>"). It interposes
// eglSwapBuffers and nothing else, so the audio threads and Engine's own code are untouched.
//
// Measured on an SC LIVE 4 (28-12-2026): while decks play, the render thread is busy all the
// time (89% of a core, nearly never blocked on vsync), so frames miss the 59.34 Hz panel
// unevenly. With a cap, the render thread sleeps before presenting until the next frame is
// due: every frame gets the same time and the core gets room.
//
// Switch: /data/enginex/framecap.conf holds the target rate, e.g. "30". "0", "off", an empty
// or a missing file means no cap. The file is checked once a second, so a change applies
// live, without restarting Engine.
//
// Statistics: /run/enginex/frame-stats is rewritten every 5 s with the frames of that
// window, always, also without a cap:
//   time=<unix> cap=<fps> frames=<n> fps=<x> v1=<n> v2=<n> v3=<n> v4=<n> max_ms=<x> slept_ms=<n>
// vN counts frame intervals of about N panel refreshes (v4 is 4 or more).
//
// ENGINEX_FRAMECAP_CONF and ENGINEX_FRAMECAP_STATS override both paths (tests).
#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

typedef unsigned int EGLBoolean;
typedef void *EGLDisplay;
typedef void *EGLSurface;

#define NS 1000000000LL
#define PANEL_HZ 59.34
#define MAX_FPS 60
// Present this much before the due time, so the flip still lands on the intended refresh.
#define MARGIN_NS 3000000LL
#define STATS_EVERY_NS (5 * NS)
#define CONF_EVERY_NS NS

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * NS + ts.tv_nsec;
}

static const char *conf_path(void) {
    const char *p = getenv("ENGINEX_FRAMECAP_CONF");
    return p && *p ? p : "/data/enginex/framecap.conf";
}

static const char *stats_path(void) {
    const char *p = getenv("ENGINEX_FRAMECAP_STATS");
    return p && *p ? p : "/run/enginex/frame-stats";
}

// Only Engine's render thread presents, so this state is used by one thread. Thread-local
// keeps a second presenting thread (if there ever is one) from disturbing the pacing.
static __thread int cap_fps;
static __thread int64_t conf_checked, conf_mtime = -1, conf_size = -1;
static __thread int64_t last_enter, window_start, slept_ns, max_dt;
static __thread unsigned frames, v[4];

static int parse_fps(const char *s) {
    while (*s == ' ' || *s == '\t') s++;
    if (!strncmp(s, "off", 3)) return 0;
    char *end;
    long n = strtol(s, &end, 10);
    if (end == s || n <= 0) return 0;
    return n > MAX_FPS ? MAX_FPS : (int)n;
}

static void read_conf(int64_t now) {
    if (conf_checked && now - conf_checked < CONF_EVERY_NS) return;
    conf_checked = now;
    struct stat st;
    if (stat(conf_path(), &st)) {
        if (conf_mtime != -2) fprintf(stderr, "framecap: no %s, no cap\n", conf_path());
        conf_mtime = -2;
        cap_fps = 0;
        return;
    }
    int64_t mtime = (int64_t)st.st_mtim.tv_sec * NS + st.st_mtim.tv_nsec;
    if (mtime == conf_mtime && (int64_t)st.st_size == conf_size) return;
    conf_mtime = mtime;
    conf_size = st.st_size;
    char buf[32] = {0};
    int fd = open(conf_path(), O_RDONLY | O_CLOEXEC);
    if (fd >= 0) {
        ssize_t r = read(fd, buf, sizeof buf - 1);
        if (r < 0) buf[0] = 0;
        close(fd);
    }
    int fps = parse_fps(buf);
    if (fps != cap_fps) fprintf(stderr, "framecap: cap %d fps\n", fps);
    cap_fps = fps;
}

static void write_stats(int64_t now) {
    double secs = (double)(now - window_start) / NS;
    char line[256];
    int n = snprintf(line, sizeof line,
                     "time=%lld cap=%d frames=%u fps=%.1f v1=%u v2=%u v3=%u v4=%u max_ms=%.1f slept_ms=%lld\n",
                     (long long)time(NULL), cap_fps, frames, secs > 0 ? frames / secs : 0.0, v[0], v[1], v[2],
                     v[3], (double)max_dt / 1e6, (long long)(slept_ns / 1000000));
    if (n <= 0 || n >= (int)sizeof line) return;
    char tmp[512];
    if (snprintf(tmp, sizeof tmp, "%s.tmp", stats_path()) >= (int)sizeof tmp) return;
    int fd = open(tmp, O_WRONLY | O_CREAT | O_TRUNC | O_CLOEXEC, 0644);
    if (fd < 0) return;
    ssize_t w = write(fd, line, (size_t)n);
    close(fd);
    if (w == n) rename(tmp, stats_path());
    else unlink(tmp);
}

static void count_frame(int64_t now) {
    if (!window_start) window_start = now;
    if (last_enter) {
        int64_t dt = now - last_enter;
        double refreshes = (double)dt * PANEL_HZ / NS;
        int slot = refreshes < 1.5 ? 0 : refreshes < 2.5 ? 1 : refreshes < 3.5 ? 2 : 3;
        v[slot]++;
        if (dt > max_dt) max_dt = dt;
    }
    frames++;
    if (now - window_start >= STATS_EVERY_NS) {
        write_stats(now);
        window_start = now;
        frames = 0;
        memset(v, 0, sizeof v);
        max_dt = 0;
        slept_ns = 0;
    }
}

static void pace(int64_t now) {
    if (cap_fps <= 0 || !last_enter) return;
    int64_t due = last_enter + NS / cap_fps - MARGIN_NS;
    if (due <= now) return;
    struct timespec ts = {(time_t)(due / NS), (long)(due % NS)};
    while (clock_nanosleep(CLOCK_MONOTONIC, TIMER_ABSTIME, &ts, NULL) == EINTR) {
    }
    slept_ns += due - now;
}

EGLBoolean eglSwapBuffers(EGLDisplay dpy, EGLSurface surface) {
    static EGLBoolean (*real)(EGLDisplay, EGLSurface);
    if (!real) {
        real = (EGLBoolean (*)(EGLDisplay, EGLSurface))dlsym(RTLD_NEXT, "eglSwapBuffers");
        if (!real) return 0;
    }
    int64_t now = now_ns();
    read_conf(now);
    pace(now);
    // Count from the moment the frame is handed over, after any wait: that is the cadence on screen.
    int64_t enter = now_ns();
    count_frame(enter);
    last_enter = enter;
    return real(dpy, surface);
}
