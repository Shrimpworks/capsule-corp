// Test executable only. The parent generates record.h before exec.
#include "startup.h"
#include "record.h"
#include <errno.h>
#include <fcntl.h>
#include <unistd.h>
#include <sys/resource.h>

int main(int argc, char **argv, char **env) {
#ifdef REASONS
    if (fcntl(128, F_GETFD) >= 0) {
        struct rlimit limit;
        if (getrlimit(RLIMIT_NOFILE, &limit) != 0)
            _exit(88);
        limit.rlim_cur = 32;
        if (setrlimit(RLIMIT_NOFILE, &limit) != 0)
            _exit(89);
    }
#endif
#ifdef UNIT
    char *extra[] = {"capsule-host-runner", "extra", NULL};
    if (check_startup(2, argv, env, &record) != BAD_ARGV ||
        check_startup(1, extra, env, &record) != BAD_ARGV ||
        check_startup(1, NULL, env, &record) != BAD_ARGV ||
        check_startup(argc, argv, NULL, &record) != BAD_ENV)
        _exit(87);
    if (check_startup(argc, argv, env, NULL) != BAD_CUSTODY)
        _exit(90);
    for (int i = 0; i < 8; i++) {
        struct inventory bad = record;
        bad.slot[i].supervisor_owned = false;
        if (check_startup(argc, argv, env, &bad) != BAD_CUSTODY)
            _exit(91);
        bad = record;
        bad.slot[i].device++;
        if (check_startup(argc, argv, env, &bad) != BAD_CUSTODY)
            _exit(92);
        bad = record;
        bad.slot[i].inode++;
        if (check_startup(argc, argv, env, &bad) != BAD_CUSTODY)
            _exit(93);
        bad = record;
        bad.slot[i].direction ^= 1;
        if (check_startup(argc, argv, env, &bad) != BAD_CUSTODY)
            _exit(94);
        bad = record;
        bad.slot[i].type = 0;
        if (check_startup(argc, argv, env, &bad) != BAD_CUSTODY)
            _exit(95);
        if (fcntl(i, F_SETFD, FD_CLOEXEC) || check_startup(argc, argv, env, &record) != BAD_FLAGS ||
            fcntl(i, F_SETFD, 0))
            _exit(96);
    }
    struct inventory bad = record;
    bad.slot[0].special++;
    if (check_startup(argc, argv, env, &bad) != BAD_CUSTODY)
        _exit(97);
#endif
    enum refusal reason = check_startup(argc, argv, env, &record);
#ifdef REASONS
    if (reason == EXTRA_FD) {
        for (int i = 8; i <= 128; i++)
            if (fcntl(i, F_GETFD) != -1 || errno != EBADF)
                _exit(98);
        for (int i = 0; i < 8; i++)
            if (fcntl(i, F_GETFD) != 0)
                _exit(99);
    }
    _exit(reason);
#else
    _exit(reason == STRUCTURAL_ONLY ? 0 : 125);
#endif
}
