// A render loop that takes <work_ms> per frame and presents with eglSwapBuffers, for <secs>.
// Prints the frames presented per second.
#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <time.h>
unsigned int eglSwapBuffers(void *, void *);
unsigned fake_swaps(void);
static double now(void) { struct timespec t; clock_gettime(CLOCK_MONOTONIC, &t); return t.tv_sec + t.tv_nsec / 1e9; }
int main(int argc, char **argv) {
    double work = atof(argv[1]) / 1000, secs = atof(argv[2]);
    double start = now(), end = start + secs;
    unsigned before = fake_swaps();
    while (now() < end) {
        struct timespec w = {0, (long)(work * 1e9)};
        nanosleep(&w, NULL);
        eglSwapBuffers(0, 0);
    }
    printf("fps=%.1f\n", (fake_swaps() - before) / (now() - start));
    return 0;
}
