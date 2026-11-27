package app

// RecoverStaticNested solves captured static nonce pairs offline and verifies
// the recovered key against the connected card.
func (b *Bindings) RecoverStaticNested(request StaticNestedRecoverRequestDTO) (StaticNestedRecoverResultDTO, error) {
	return b.service.RecoverStaticNested(request)
}

// GetStaticNestedStatus reports whether the bundled solver is present.
func (b *Bindings) GetStaticNestedStatus() StaticNestedStatusDTO {
	return b.service.StaticNestedStatus()
}
