### Changed

- **codec-registry**: The message of `ErrCodecNotSupported` now starts with `codec: `, like `codec: "json" is not supported in this build`. The rest of the message is now also true for a custom type: a built-in format needs its package imported, and `pkg/factory` creates only the built-in formats. ([#71](../../issues/71))
