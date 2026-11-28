
apk_x/lib/arm64-v8a/libmfoc.so:	file format elf64-littleaarch64

Disassembly of section .text:

000000000000994c <mf_enhanced_auth_thirdcard>:
    994c:      	stp	x28, x27, [sp, #-0x60]!
    9950:      	stp	x26, x25, [sp, #0x10]
    9954:      	stp	x24, x23, [sp, #0x20]
    9958:      	stp	x22, x21, [sp, #0x30]
    995c:      	stp	x20, x19, [sp, #0x40]
    9960:      	stp	x29, x30, [sp, #0x50]
    9964:      	add	x29, sp, #0x50
    9968:      	sub	sp, sp, #0x280
    996c:      	mrs	x19, TPIDR_EL0
    9970:      	ldr	x8, [x19, #0x28]
    9974:      	sxtw	x20, w0
    9978:      	sbfiz	x9, x0, #4, #32
    997c:      	sub	x9, x9, x20
    9980:      	stur	x8, [x29, #-0x60]
    9984:      	str	wzr, [sp, #0x3c]
    9988:      	strb	wzr, [sp, #0x5c]
    998c:      	ldr	x8, [x2, #0x128]
    9990:      	mov	w22, w1
    9994:      	add	x0, sp, #0x5c
    9998:      	mov	w1, #0x2                // =2
    999c:      	add	x8, x8, x9
    99a0:      	ldrb	w9, [x8, #0xe]
    99a4:      	strh	wzr, [sp, #0x5e]
    99a8:      	strb	wzr, [sp, #0x58]
    99ac:      	mov	w23, w7
    99b0:      	strb	w9, [sp, #0x5d]
    99b4:      	ldrb	w9, [x8, #0xe]
    99b8:      	strh	wzr, [sp, #0x5a]
    99bc:      	stp	xzr, xzr, [sp, #0x48]
    99c0:      	str	xzr, [sp, #0x40]
    99c4:      	strb	w9, [sp, #0x59]
    99c8:      	ldrb	w8, [x8, #0xc]
    99cc:      	mov	w25, w6
    99d0:      	mov	x21, x3
    99d4:      	mov	x24, x2
    99d8:      	cmp	w8, #0x0
    99dc:      	mov	w8, #0x60               // =96
    99e0:      	cinc	w8, w8, eq
    99e4:      	strb	w8, [sp, #0x5c]
    99e8:      	bl	0x6820 <iso14443a_crc_append@plt>
    99ec:      	mov	w1, #0x3                // =3
    99f0:      	mov	x0, x21
    99f4:      	mov	w2, wzr
    99f8:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    99fc:      	tbnz	w0, #0x1f, 0x9ae0 <mf_enhanced_auth_thirdcard+0x194>
    9a00:      	mov	w1, #0xb                // =11
    9a04:      	mov	x0, x21
    9a08:      	mov	w2, wzr
    9a0c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    9a10:      	tbnz	w0, #0x1f, 0x9aec <mf_enhanced_auth_thirdcard+0x1a0>
    9a14:      	add	x1, sp, #0x5c
    9a18:      	add	x3, sp, #0x168
    9a1c:      	mov	w2, #0x4                // =4
    9a20:      	mov	w4, #0x108              // =264
    9a24:      	mov	x0, x21
    9a28:      	mov	w5, wzr
    9a2c:      	bl	0x6be0 <nfc_initiator_transceive_bytes@plt>
    9a30:      	tbnz	w0, #0x1f, 0x9af8 <mf_enhanced_auth_thirdcard+0x1ac>
    9a34:      	mov	w1, #0xb                // =11
    9a38:      	mov	w2, #0x1                // =1
    9a3c:      	mov	x0, x21
    9a40:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    9a44:      	tbnz	w0, #0x1f, 0x9b04 <mf_enhanced_auth_thirdcard+0x1b8>
    9a48:      	adrp	x9, 0x38000
    9a4c:      	adrp	x10, 0x38000
    9a50:      	ldr	w8, [sp, #0x168]
    9a54:      	ldr	x9, [x9, #0xe08]
    9a58:      	ldr	x10, [x10, #0xe10]
    9a5c:      	adrp	x13, 0x38000
    9a60:      	rev	w8, w8
    9a64:      	ldr	w11, [x9]
    9a68:      	ldr	w12, [x10]
    9a6c:      	ldr	x13, [x13, #0xdb0]
    9a70:      	str	w8, [x10]
    9a74:      	str	w8, [sp, #0x24]
    9a78:      	str	w12, [x9]
    9a7c:      	ldr	x9, [x29, #0x18]
    9a80:      	str	w11, [x13]
    9a84:      	ldr	x8, [x24, #0x128]
    9a88:      	ldr	x10, [x29, #0x10]
    9a8c:      	str	x9, [sp, #0x10]
    9a90:      	lsl	x9, x20, #4
    9a94:      	sub	x9, x9, x20
    9a98:      	add	x8, x8, x9
    9a9c:      	ldrb	w9, [x8, #0xc]
    9aa0:      	str	x10, [sp, #0x8]
    9aa4:      	stp	x19, x21, [sp, #0x28]
    9aa8:      	stp	w23, w22, [sp, #0x18]
    9aac:      	str	w25, [sp, #0x20]
    9ab0:      	cbz	w9, 0x9b48 <mf_enhanced_auth_thirdcard+0x1fc>
    9ab4:      	ldrb	w10, [x8]
    9ab8:      	ldrb	w11, [x8, #0x1]
    9abc:      	ldrb	w12, [x8, #0x2]
    9ac0:      	ldrb	w13, [x8, #0x3]
    9ac4:      	ldrb	w9, [x8, #0x4]
    9ac8:      	bfi	x11, x10, #8, #8
    9acc:      	bfi	x12, x11, #8, #16
    9ad0:      	bfi	x13, x12, #8, #24
    9ad4:      	bfi	x9, x13, #8, #56
    9ad8:      	add	x8, x8, #0x5
    9adc:      	b	0x9b70 <mf_enhanced_auth_thirdcard+0x224>
    9ae0:      	adrp	x1, 0x31000 <combrute+0x70>
    9ae4:      	add	x1, x1, #0xdad
    9ae8:      	b	0x9b0c <mf_enhanced_auth_thirdcard+0x1c0>
    9aec:      	adrp	x1, 0x31000 <combrute+0x70>
    9af0:      	add	x1, x1, #0xec1
    9af4:      	b	0x9b0c <mf_enhanced_auth_thirdcard+0x1c0>
    9af8:      	adrp	x1, 0x31000 <combrute+0x70>
    9afc:      	add	x1, x1, #0xee6
    9b00:      	b	0x9b0c <mf_enhanced_auth_thirdcard+0x1c0>
    9b04:      	adrp	x1, 0x31000 <combrute+0x70>
    9b08:      	add	x1, x1, #0xf0e
    9b0c:      	mov	x0, x21
    9b10:      	bl	0x6b50 <nfc_perror@plt>
    9b14:      	mov	w0, #-0x1               // =-1
    9b18:      	ldr	x8, [x19, #0x28]
    9b1c:      	ldur	x9, [x29, #-0x60]
    9b20:      	cmp	x8, x9
    9b24:      	b.ne	0x9fd8 <mf_enhanced_auth_thirdcard+0x68c>
    9b28:      	add	sp, sp, #0x280
    9b2c:      	ldp	x29, x30, [sp, #0x50]
    9b30:      	ldp	x20, x19, [sp, #0x40]
    9b34:      	ldp	x22, x21, [sp, #0x30]
    9b38:      	ldp	x24, x23, [sp, #0x20]
    9b3c:      	ldp	x26, x25, [sp, #0x10]
    9b40:      	ldp	x28, x27, [sp], #0x60
    9b44:      	ret
    9b48:      	ldrb	w10, [x8, #0x6]
    9b4c:      	ldrb	w11, [x8, #0x7]
    9b50:      	ldrb	w12, [x8, #0x8]
    9b54:      	ldrb	w13, [x8, #0x9]
    9b58:      	ldrb	w9, [x8, #0xa]
    9b5c:      	bfi	x11, x10, #8, #8
    9b60:      	bfi	x12, x11, #8, #16
    9b64:      	bfi	x13, x12, #8, #24
    9b68:      	bfi	x9, x13, #8, #56
    9b6c:      	add	x8, x8, #0xb
    9b70:      	ldrb	w0, [x8]
    9b74:      	mov	w22, #0x22c0            // =8896
    9b78:      	mov	w21, #0xc9c0            // =51648
    9b7c:      	mov	w20, #0xc8b0            // =51376
    9b80:      	bfi	x0, x9, #8, #56
    9b84:      	movk	w22, #0xf, lsl #16
    9b88:      	movk	w21, #0x6, lsl #16
    9b8c:      	movk	w20, #0x3, lsl #16
    9b90:      	bl	0x6770 <crypto1_create@plt>
    9b94:      	ldr	w8, [sp, #0x168]
    9b98:      	ldr	w9, [x24, #0x144]
    9b9c:      	mov	w2, wzr
    9ba0:      	mov	x23, x0
    9ba4:      	rev	w8, w8
    9ba8:      	eor	w1, w9, w8
    9bac:      	bl	0x69f0 <crypto1_word@plt>
    9bb0:      	mov	x19, xzr
    9bb4:      	add	x26, sp, #0x3c
    9bb8:      	add	x27, sp, #0x48
    9bbc:      	mov	w25, #0xd938            // =55608
    9bc0:      	add	x28, sp, #0x40
    9bc4:      	ldrb	w24, [x26, x19]
    9bc8:      	mov	x0, x23
    9bcc:      	mov	w2, wzr
    9bd0:      	mov	w1, w24
    9bd4:      	bl	0x68f0 <crypto1_byte@plt>
    9bd8:      	eor	w8, w0, w24
    9bdc:      	strb	w8, [x27, x19]
    9be0:      	ldr	w8, [x23]
    9be4:      	mov	w11, #0xe458            // =58456
    9be8:      	movk	w11, #0x1, lsl #16
    9bec:      	mov	w0, w24
    9bf0:      	and	x9, x8, #0xf
    9bf4:      	ubfx	w10, w8, #4, #4
    9bf8:      	lsr	w9, w22, w9
    9bfc:      	lsr	w10, w21, w10
    9c00:      	and	w9, w9, #0x10
    9c04:      	bfxil	w9, w10, #0, #4
    9c08:      	ubfx	w10, w8, #8, #4
    9c0c:      	lsr	w10, w20, w10
    9c10:      	bfxil	w9, w10, #0, #3
    9c14:      	ubfx	w10, w8, #12, #4
    9c18:      	ubfx	w8, w8, #16, #4
    9c1c:      	lsr	w10, w11, w10
    9c20:      	bfxil	w9, w10, #0, #2
    9c24:      	lsr	w8, w25, w8
    9c28:      	bfxil	w9, w8, #0, #1
    9c2c:      	mov	w8, #0xe80a             // =59402
    9c30:      	movk	w8, #0xec57, lsl #16
    9c34:      	lsr	w20, w8, w9
    9c38:      	bl	0x6980 <oddparity@plt>
    9c3c:      	and	w8, w20, #0x1
    9c40:      	eor	w8, w8, w0
    9c44:      	mov	w20, #0xc8b0            // =51376
    9c48:      	strb	w8, [x28, x19]
    9c4c:      	add	x19, x19, #0x1
    9c50:      	movk	w20, #0x3, lsl #16
    9c54:      	cmp	x19, #0x4
    9c58:      	b.ne	0x9bc4 <mf_enhanced_auth_thirdcard+0x278>
    9c5c:      	ldr	w0, [sp, #0x24]
    9c60:      	mov	w1, #0x20               // =32
    9c64:      	bl	0x6ae0 <prng_successor@plt>
    9c68:      	add	x8, sp, #0x40
    9c6c:      	add	x9, sp, #0x48
    9c70:      	mov	w21, #0xe80a            // =59402
    9c74:      	mov	w22, #0x22c0            // =8896
    9c78:      	mov	w28, #0xc9c0            // =51648
    9c7c:      	mov	w24, w0
    9c80:      	mov	x25, xzr
    9c84:      	orr	x26, x8, #0x4
    9c88:      	orr	x19, x9, #0x4
    9c8c:      	mov	w27, #0xd938            // =55608
    9c90:      	movk	w21, #0xec57, lsl #16
    9c94:      	movk	w22, #0xf, lsl #16
    9c98:      	movk	w28, #0x6, lsl #16
    9c9c:      	mov	w1, #0x8                // =8
    9ca0:      	mov	w0, w24
    9ca4:      	bl	0x6ae0 <prng_successor@plt>
    9ca8:      	mov	w24, w0
    9cac:      	mov	x0, x23
    9cb0:      	mov	w1, wzr
    9cb4:      	mov	w2, wzr
    9cb8:      	bl	0x68f0 <crypto1_byte@plt>
    9cbc:      	eor	w8, w0, w24
    9cc0:      	strb	w8, [x19, x25]
    9cc4:      	ldr	w8, [x23]
    9cc8:      	mov	w11, #0xe458            // =58456
    9ccc:      	movk	w11, #0x1, lsl #16
    9cd0:      	mov	w0, w24
    9cd4:      	and	x9, x8, #0xf
    9cd8:      	ubfx	w10, w8, #4, #4
    9cdc:      	lsr	w9, w22, w9
    9ce0:      	lsr	w10, w28, w10
    9ce4:      	and	w9, w9, #0x10
    9ce8:      	bfxil	w9, w10, #0, #4
    9cec:      	ubfx	w10, w8, #8, #4
    9cf0:      	lsr	w10, w20, w10
    9cf4:      	bfxil	w9, w10, #0, #3
    9cf8:      	ubfx	w10, w8, #12, #4
    9cfc:      	ubfx	w8, w8, #16, #4
    9d00:      	lsr	w10, w11, w10
    9d04:      	bfxil	w9, w10, #0, #2
    9d08:      	lsr	w8, w27, w8
    9d0c:      	bfxil	w9, w8, #0, #1
    9d10:      	lsr	w20, w21, w9
    9d14:      	bl	0x6980 <oddparity@plt>
    9d18:      	and	w8, w20, #0x1
    9d1c:      	eor	w8, w8, w0
    9d20:      	mov	w20, #0xc8b0            // =51376
    9d24:      	strb	w8, [x26, x25]
    9d28:      	add	x25, x25, #0x1
    9d2c:      	movk	w20, #0x3, lsl #16
    9d30:      	cmp	x25, #0x4
    9d34:      	b.ne	0x9c9c <mf_enhanced_auth_thirdcard+0x350>
    9d38:      	ldr	x19, [sp, #0x30]
    9d3c:      	mov	w1, #0x4                // =4
    9d40:      	mov	w2, wzr
    9d44:      	mov	x0, x19
    9d48:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    9d4c:      	tbnz	w0, #0x1f, 0x9f50 <mf_enhanced_auth_thirdcard+0x604>
    9d50:      	add	x1, sp, #0x48
    9d54:      	add	x3, sp, #0x40
    9d58:      	add	x4, sp, #0x168
    9d5c:      	add	x6, sp, #0x60
    9d60:      	mov	w2, #0x40               // =64
    9d64:      	mov	w5, #0x108              // =264
    9d68:      	mov	x0, x19
    9d6c:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    9d70:      	cmp	w0, #0x20
    9d74:      	b.ne	0x9f64 <mf_enhanced_auth_thirdcard+0x618>
    9d78:      	mov	w1, #0x20               // =32
    9d7c:      	mov	w0, w24
    9d80:      	bl	0x6ae0 <prng_successor@plt>
    9d84:      	mov	w24, w0
    9d88:      	mov	x0, x23
    9d8c:      	mov	w1, wzr
    9d90:      	mov	w2, wzr
    9d94:      	bl	0x69f0 <crypto1_word@plt>
    9d98:      	ldrb	w8, [sp, #0x168]
    9d9c:      	ldrb	w9, [sp, #0x169]
    9da0:      	ldrb	w10, [sp, #0x16a]
    9da4:      	ldrb	w11, [sp, #0x16b]
    9da8:      	bfi	x9, x8, #8, #8
    9dac:      	bfi	x10, x9, #8, #16
    9db0:      	bfi	x11, x10, #8, #24
    9db4:      	mov	w8, w0
    9db8:      	eor	x8, x11, x8
    9dbc:      	cmp	x8, w24, uxtw
    9dc0:      	b.ne	0x9f7c <mf_enhanced_auth_thirdcard+0x630>
    9dc4:      	ldr	w8, [sp, #0x20]
    9dc8:      	and	w8, w8, #0xff
    9dcc:      	cmp	w8, #0x72
    9dd0:      	b.ne	0x9f30 <mf_enhanced_auth_thirdcard+0x5e4>
    9dd4:      	ldr	w8, [sp, #0x18]
    9dd8:      	add	x0, sp, #0x5c
    9ddc:      	mov	w1, #0x2                // =2
    9de0:      	tst	w8, #0x1
    9de4:      	mov	w8, #0x60               // =96
    9de8:      	cinc	w8, w8, eq
    9dec:      	strb	w8, [sp, #0x5c]
    9df0:      	ldr	w8, [sp, #0x1c]
    9df4:      	strb	w8, [sp, #0x5d]
    9df8:      	bl	0x6820 <iso14443a_crc_append@plt>
    9dfc:      	mov	w21, #0xe80a            // =59402
    9e00:      	mov	w22, #0x22c0            // =8896
    9e04:      	mov	w28, #0xc9c0            // =51648
    9e08:      	mov	w19, #0xe458            // =58456
    9e0c:      	mov	x24, xzr
    9e10:      	add	x25, sp, #0x58
    9e14:      	mov	w26, #0xd938            // =55608
    9e18:      	add	x27, sp, #0x50
    9e1c:      	movk	w21, #0xec57, lsl #16
    9e20:      	movk	w22, #0xf, lsl #16
    9e24:      	movk	w28, #0x6, lsl #16
    9e28:      	movk	w19, #0x1, lsl #16
    9e2c:      	mov	x0, x23
    9e30:      	mov	w1, wzr
    9e34:      	mov	w2, wzr
    9e38:      	bl	0x68f0 <crypto1_byte@plt>
    9e3c:      	add	x8, sp, #0x5c
    9e40:      	ldrb	w8, [x8, x24]
    9e44:      	eor	w9, w8, w0
    9e48:      	strb	w9, [x25, x24]
    9e4c:      	ldr	w9, [x23]
    9e50:      	mov	w0, w8
    9e54:      	and	x10, x9, #0xf
    9e58:      	ubfx	w11, w9, #4, #4
    9e5c:      	lsr	w10, w22, w10
    9e60:      	lsr	w11, w28, w11
    9e64:      	and	w10, w10, #0x10
    9e68:      	bfxil	w10, w11, #0, #4
    9e6c:      	ubfx	w11, w9, #8, #4
    9e70:      	lsr	w11, w20, w11
    9e74:      	bfxil	w10, w11, #0, #3
    9e78:      	ubfx	w11, w9, #12, #4
    9e7c:      	ubfx	w9, w9, #16, #4
    9e80:      	lsr	w11, w19, w11
    9e84:      	bfxil	w10, w11, #0, #2
    9e88:      	lsr	w9, w26, w9
    9e8c:      	bfxil	w10, w9, #0, #1
    9e90:      	lsr	w20, w21, w10
    9e94:      	bl	0x6980 <oddparity@plt>
    9e98:      	and	w8, w20, #0x1
    9e9c:      	eor	w8, w8, w0
    9ea0:      	mov	w20, #0xc8b0            // =51376
    9ea4:      	strb	w8, [x27, x24]
    9ea8:      	add	x24, x24, #0x1
    9eac:      	movk	w20, #0x3, lsl #16
    9eb0:      	cmp	x24, #0x4
    9eb4:      	b.ne	0x9e2c <mf_enhanced_auth_thirdcard+0x4e0>
    9eb8:      	ldr	x19, [sp, #0x30]
    9ebc:      	add	x1, sp, #0x58
    9ec0:      	add	x3, sp, #0x50
    9ec4:      	add	x4, sp, #0x168
    9ec8:      	add	x6, sp, #0x60
    9ecc:      	mov	w2, #0x20               // =32
    9ed0:      	mov	w5, #0x108              // =264
    9ed4:      	mov	x0, x19
    9ed8:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    9edc:      	tbnz	w0, #0x1f, 0x9fa8 <mf_enhanced_auth_thirdcard+0x65c>
    9ee0:      	mov	w1, #0x4                // =4
    9ee4:      	mov	w2, #0x1                // =1
    9ee8:      	mov	x0, x19
    9eec:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    9ef0:      	tbnz	w0, #0x1f, 0x9fc0 <mf_enhanced_auth_thirdcard+0x674>
    9ef4:      	mov	w1, #0x3                // =3
    9ef8:      	mov	w2, #0x1                // =1
    9efc:      	mov	x0, x19
    9f00:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    9f04:      	tbnz	w0, #0x1f, 0x9fcc <mf_enhanced_auth_thirdcard+0x680>
    9f08:      	ldr	w8, [sp, #0x168]
    9f0c:      	adrp	x9, 0x38000
    9f10:      	ldr	x9, [x9, #0xe78]
    9f14:      	rev	w10, w8
    9f18:      	str	w10, [x9]
    9f1c:      	ldr	x9, [sp, #0x8]
    9f20:      	str	w8, [x9]
    9f24:      	ldr	w8, [sp, #0x60]
    9f28:      	ldr	x9, [sp, #0x10]
    9f2c:      	str	w8, [x9]
    9f30:      	mov	x0, x23
    9f34:      	bl	0x68a0 <crypto1_destroy@plt>
    9f38:      	adrp	x8, 0x38000
    9f3c:      	ldr	x8, [x8, #0xe20]
    9f40:      	add	x0, x8, #0x98
    9f44:      	bl	0x6830 <fflush@plt>
    9f48:      	mov	w0, wzr
    9f4c:      	b	0x9fa0 <mf_enhanced_auth_thirdcard+0x654>
    9f50:      	adrp	x1, 0x31000 <combrute+0x70>
    9f54:      	add	x1, x1, #0xdce
    9f58:      	mov	x0, x19
    9f5c:      	bl	0x6b50 <nfc_perror@plt>
    9f60:      	b	0x9f9c <mf_enhanced_auth_thirdcard+0x650>
    9f64:      	adrp	x8, 0x38000
    9f68:      	ldr	x8, [x8, #0xe20]
    9f6c:      	adrp	x0, 0x31000 <combrute+0x70>
    9f70:      	add	x0, x0, #0xf2b
    9f74:      	mov	w1, #0x23               // =35
    9f78:      	b	0x9f90 <mf_enhanced_auth_thirdcard+0x644>
    9f7c:      	adrp	x8, 0x38000
    9f80:      	ldr	x8, [x8, #0xe20]
    9f84:      	adrp	x0, 0x31000 <combrute+0x70>
    9f88:      	add	x0, x0, #0xf4f
    9f8c:      	mov	w1, #0x2f               // =47
    9f90:      	add	x3, x8, #0x130
    9f94:      	mov	w2, #0x1                // =1
    9f98:      	bl	0x6c40 <fwrite@plt>
    9f9c:      	mov	w0, #-0x1               // =-1
    9fa0:      	ldr	x19, [sp, #0x28]
    9fa4:      	b	0x9b18 <mf_enhanced_auth_thirdcard+0x1cc>
    9fa8:      	adrp	x8, 0x38000
    9fac:      	ldr	x8, [x8, #0xe20]
    9fb0:      	adrp	x0, 0x31000 <combrute+0x70>
    9fb4:      	add	x0, x0, #0xf7f
    9fb8:      	mov	w1, #0x2b               // =43
    9fbc:      	b	0x9f90 <mf_enhanced_auth_thirdcard+0x644>
    9fc0:      	adrp	x1, 0x31000 <combrute+0x70>
    9fc4:      	add	x1, x1, #0xfab
    9fc8:      	b	0x9f58 <mf_enhanced_auth_thirdcard+0x60c>
    9fcc:      	adrp	x1, 0x31000 <combrute+0x70>
    9fd0:      	add	x1, x1, #0xfd9
    9fd4:      	b	0x9f58 <mf_enhanced_auth_thirdcard+0x60c>
    9fd8:      	bl	0x6860 <__stack_chk_fail@plt>
