// A stand-in libEGL: eglSwapBuffers only counts, like a present that returns at once.
static unsigned swaps;
unsigned fake_swaps(void) { return swaps; }
unsigned int eglSwapBuffers(void *dpy, void *surface) { (void)dpy; (void)surface; swaps++; return 1; }
