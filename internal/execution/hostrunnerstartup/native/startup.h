#ifndef CAPSULE_STARTUP_H
#define CAPSULE_STARTUP_H

#include <stdbool.h>
#include <sys/stat.h>

enum refusal {
    STRUCTURAL_ONLY = 1, BAD_ARGV, BAD_ENV, BAD_CWD, BAD_FLAGS,
    BAD_TYPE, BAD_DIRECTION, BAD_IDENTITY, ALIAS, BAD_ROOT,
    BAD_CUSTODY, EXTRA_FD, INVENTORY_ERROR
};

struct endpoint {
    dev_t device;
    ino_t inode;
    dev_t special;
    mode_t type;
    int direction;
    bool supervisor_owned;
};

struct inventory {
    struct endpoint slot[8];
};

// Passive Darwin fixture only. No return value authorizes startup.
// Call single-threaded, with a separate parent record kept live throughout.
enum refusal check_startup(int argc, char *const argv[], char *const env[],
                           const struct inventory *custody);

// Destructive. Only for a disposable single-threaded child. Exit on error.
enum refusal close_extras(void);

#endif
