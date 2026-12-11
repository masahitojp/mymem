#ifndef MYSQL_WASIX_STATIC_DLFCN_H
#define MYSQL_WASIX_STATIC_DLFCN_H
#ifndef __wasi__
#error "The static loader header is for the WASIX experiment"
#endif
#include <errno.h>
#include <stddef.h>

#define RTLD_LAZY 1
#define RTLD_NOW 2
#define RTLD_LOCAL 0
#define RTLD_GLOBAL 0x100
#define RTLD_DEFAULT ((void *)0)

#ifdef __cplusplus
static thread_local int mysql_static_dl_error;
#else
static _Thread_local int mysql_static_dl_error;
#endif

/* Keep callers' error paths while building without a dynamic loader. */
static inline void *dlopen(const char *name, int flags) {
    (void)name;
    (void)flags;
    errno = ENOSYS;
    mysql_static_dl_error = 1;
    return NULL;
}

static inline void *dlsym(void *handle, const char *name) {
    (void)handle;
    (void)name;
    errno = ENOSYS;
    mysql_static_dl_error = 1;
    return NULL;
}

static inline int dlclose(void *handle) {
    (void)handle;
    errno = ENOSYS;
    mysql_static_dl_error = 1;
    return -1;
}

static inline const char *dlerror(void) {
    if (!mysql_static_dl_error) return NULL;
    mysql_static_dl_error = 0;
    return "Dynamic loading is unavailable in the static WASIX build";
}
#endif
