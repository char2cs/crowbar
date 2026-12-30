#pragma once

#include <stddef.h>
#include <stdint.h>

typedef struct {
  const uint8_t *_Nullable bytes;
  size_t length;
} CrowbarAnswer;

typedef struct {
  const void *_Nonnull object;
  CrowbarAnswer (*_Nonnull ask)(const void *_Nonnull object,
                                const uint8_t *_Nullable bytes,
                                size_t length);
  void (*_Nonnull tell)(const void *_Nonnull object,
                        const uint8_t *_Nullable bytes,
                        size_t length);
} CrowbarDone;

void crowbar_main(void *_Nullable swift,
                  void (*_Nonnull show)(void *_Nullable swift,
                                        const uint8_t *_Nullable bytes,
                                        size_t length),
                  CrowbarDone *_Nonnull done);
