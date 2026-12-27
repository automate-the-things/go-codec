### Changed

- **codec-factory**: `factory.New` returns `codec.ErrCodecNotSupported` for a registered type it cannot build, and the new `factory.ErrUseNewProtoBuf` for `codec.ProtoBuf`. Callers can match both with `errors.As` and `errors.Is` instead of the message text. ([#71](../../issues/71))
