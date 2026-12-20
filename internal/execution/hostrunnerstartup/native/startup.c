#include "startup.h"

#include <fcntl.h>
#include <libproc.h>
#include <string.h>
#include <unistd.h>

// A full buffer might be truncated. Never infer inventory from RLIMIT_NOFILE,
// which may have been lowered after a high descriptor was opened.
enum refusal close_extras(void) {
    struct proc_fdinfo list[1024];
    enum refusal result = STRUCTURAL_ONLY;
    for (int pass = 0; pass < 2; pass++) {
        int bytes = proc_pidinfo(getpid(), PROC_PIDLISTFDS, 0, list, sizeof list);
        if (bytes <= 0 || (size_t)bytes >= sizeof list || bytes % sizeof list[0])
            return INVENTORY_ERROR;
        for (size_t i = 0; i < (size_t)bytes / sizeof list[0]; i++) {
            int fd = list[i].proc_fd;
            if (fd < 0)
                return INVENTORY_ERROR;
            if (fd >= 8) {
                if (pass || close(fd) != 0)
                    return INVENTORY_ERROR;
                result = EXTRA_FD;
            }
        }
        if (result == STRUCTURAL_ONLY)
            break;
    }
    return result;
}

static enum refusal observe(int fd, struct endpoint *actual) {
    static const mode_t types[] = {S_IFCHR, S_IFIFO, S_IFIFO, S_IFIFO,
                                   S_IFREG, S_IFIFO, S_IFIFO, S_IFIFO};
    static const int modes[] = {O_RDONLY, O_WRONLY, O_WRONLY, O_RDONLY,
                                O_RDONLY, O_RDONLY, O_RDONLY, O_WRONLY};
    struct stat s;
    int flags = fcntl(fd, F_GETFL);
    if (flags < 0 || fcntl(fd, F_GETFD) != 0 || fstat(fd, &s) != 0)
        return BAD_FLAGS;
    if ((s.st_mode & S_IFMT) != types[fd])
        return BAD_TYPE;
    if ((flags & O_ACCMODE) != modes[fd])
        return BAD_DIRECTION;
    if (!s.st_ino)
        return BAD_IDENTITY;
    if (fd == 4 && (!s.st_dev || s.st_nlink || (s.st_mode & 07777) != 0400 ||
                    s.st_size != 134217728))
        return BAD_ROOT;
    *actual = (struct endpoint){s.st_dev, s.st_ino, s.st_rdev, types[fd], modes[fd], false};
    return STRUCTURAL_ONLY;
}

static bool matches(const struct endpoint *a, const struct endpoint *record) {
    return record->supervisor_owned && record->device == a->device &&
           record->inode == a->inode && record->type == a->type &&
           record->direction == a->direction &&
           (a->type != S_IFCHR || record->special == a->special);
}

enum refusal check_startup(int argc, char *const argv[], char *const env[],
                           const struct inventory *custody) {
    enum refusal result = close_extras();
    if (result != STRUCTURAL_ONLY)
        return result;
    if (argc != 1 || !argv || !argv[0] || argv[1] || strcmp(argv[0], "capsule-host-runner"))
        return BAD_ARGV;
    if (!env || env[0])
        return BAD_ENV;
    char cwd[1024];
    if (!getcwd(cwd, sizeof cwd) || strcmp(cwd, "/"))
        return BAD_CWD;
    if (!custody)
        return BAD_CUSTODY;

    struct endpoint actual[8];
    for (int fd = 0; fd < 8; fd++) {
        result = observe(fd, &actual[fd]);
        if (result != STRUCTURAL_ONLY)
            return result;
        for (int prev = 0; prev < fd; prev++) {
            if (actual[prev].device == actual[fd].device &&
                actual[prev].inode == actual[fd].inode)
                return ALIAS;
        }
        if (!matches(&actual[fd], &custody->slot[fd]))
            return BAD_CUSTODY;
    }
    return STRUCTURAL_ONLY;
}
