#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

extern int64_t zmath_bytes(const uint8_t *data, size_t n, int64_t arg);

int main(void) {
    const uint8_t text[] = "one\ntwo\n";
    const int64_t count = zmath_bytes(text, sizeof text - 1, 10);
    printf("%lld\n", (long long)count);
    return count != 2;
}
