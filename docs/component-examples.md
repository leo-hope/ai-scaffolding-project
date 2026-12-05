# Component Examples

The scaffold now includes small examples in every `internal` component directory. They demonstrate dependency direction rather than production-ready framework setup.

The module A flow is intentionally complete: `adapter/controller` calls `application/mymoduleA`, which creates a `domain/mymoduleA.Order` and persists it through the domain repository port implemented in `infra/mymoduleA`. Use this direction for new modules; adapters should not access repositories directly.

The `integration` packages demonstrate the anti-corruption-layer pattern. Put an external service contract in `integration/interface`, then provide HTTP, gRPC, or Dubbo implementations without exposing SDK-specific types to business code.

`internal/common` examples are deliberately narrow interfaces and helpers. Add shared code there only when it is independent of a particular business module.
