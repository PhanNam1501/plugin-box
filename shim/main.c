#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

int main(int argc, char *argv[]) {
    const char *rootfs = NULL;
    const char *plugin = NULL;
    int ready_fd = -1;
    int go_fd = -1;
    for (int i = 0; i < argc; i++) {
        if (strcmp(argv[i], "--rootfs") == 0 && i + 1 < argc) {
            rootfs = argv[++i];
        } else if (strcmp(argv[i], "--plugin") == 0 && i + 1 < argc) {
            plugin = argv[++i];
        } else if (strcmp(argv[i], "--ready-fd") == 0 && i + 1 < argc) {
            ready_fd = atoi(argv[++i]);
        } else if (strcmp(argv[i], "--go-fd") == 0 && i + 1 < argc) {
            go_fd = atoi(argv[++i]);
        }
    }

    if (!plugin || ready_fd < 0 || go_fd < 0) {
        fprintf(stderr, "[shim] usage: %s --rootfs <dir> --plugin <bin> --ready-fd <fd> --go-fd <fd>\n", argv[0]);
        return 1;
    }

    (void)rootfs;

    char ready_byte = 'R';
    if (write(ready_fd, &ready_byte, 1) != 1) {
        perror("[shim] write ready_fd failed");
        return 1;
    }
    fprintf(stderr, "[shim] sent 'R' (pid=%d), waiting for 'G'...\n", (int)getpid());

    char go_byte = 0;
    ssize_t n = read(go_fd, &go_byte, 1);
    if (n != 1 || go_byte != 'G') {
        fprintf(stderr, "[shim] failed waiting for 'G' (n=%zd, errno=%d)\n", n, errno);
        return 1;
    }
    fprintf(stderr, "[shim] received 'G', executing %s\n", plugin);

    close(ready_fd);
    close(go_fd);

    char *child_argv[] = { (char *)plugin, NULL };
    char *child_envp[] = { NULL };
    execve(plugin, child_argv, child_envp);

    perror("[shim] execve failed");
    return 127;
}