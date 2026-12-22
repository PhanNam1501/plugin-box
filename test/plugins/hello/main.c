#include <limits.h>
#include <stdio.h>
#include <unistd.h>

int main(void) {
    char cwd[PATH_MAX];
    if (getcwd(cwd, sizeof(cwd)) == NULL) {
        perror("getcwd");
        return 1;
    }

    printf("Hello from plugin! PID=%d, UID=%u, CWD=%s\n",
           (int)getpid(), (unsigned int)getuid(), cwd);
    return 0;
}