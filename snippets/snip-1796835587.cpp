#include <iostream>
#include <cstring>
#include <openssl/sha.h>

void sha256(const unsigned char* data, size_t len, unsigned char* output) {
    SHA256_CTX sha256;
    SHA256_Init(&sha256);
    SHA256_Update(&sha256, data, len);
    SHA256_Final(output, &sha256);
}

int main() {
    const char* input = "Hello, World!";
    unsigned char output[SHA256_DIGEST_LENGTH];
    sha256((const unsigned char*)input, strlen(input), output);
    for (int i = 0; i < SHA256_DIGEST_LENGTH; i++) {
        printf("%02x", output[i]);
    }
    return 0;
}