
apk_x/lib/arm64-v8a/libmfoc.so:	file format elf64-littleaarch64

Disassembly of section .text:

000000000000dfb8 <mf_enhanced_auth_static_s2>:
    dfb8:      	stp	x28, x27, [sp, #-0x60]!
    dfbc:      	stp	x26, x25, [sp, #0x10]
    dfc0:      	stp	x24, x23, [sp, #0x20]
    dfc4:      	stp	x22, x21, [sp, #0x30]
    dfc8:      	stp	x20, x19, [sp, #0x40]
    dfcc:      	stp	x29, x30, [sp, #0x50]
    dfd0:      	add	x29, sp, #0x50
    dfd4:      	sub	sp, sp, #0x2c0
    dfd8:      	mrs	x20, TPIDR_EL0
    dfdc:      	ldr	x8, [x20, #0x28]
    dfe0:      	sxtw	x19, w0
    dfe4:      	sbfiz	x9, x0, #4, #32
    dfe8:      	sub	x9, x9, x19
    dfec:      	stur	x8, [x29, #-0x60]
    dff0:      	str	wzr, [sp, #0x74]
    dff4:      	strb	wzr, [sp, #0x9c]
    dff8:      	ldr	x8, [x2, #0x128]
    dffc:      	mov	w26, w1
    e000:      	add	x0, sp, #0x9c
    e004:      	mov	w1, #0x2                // =2
    e008:      	add	x8, x8, x9
    e00c:      	ldrb	w9, [x8, #0xe]
    e010:      	strh	wzr, [sp, #0x9e]
    e014:      	strb	wzr, [sp, #0x98]
    e018:      	mov	w25, w7
    e01c:      	strb	w9, [sp, #0x9d]
    e020:      	ldrb	w9, [x8, #0xe]
    e024:      	strh	wzr, [sp, #0x9a]
    e028:      	stp	xzr, xzr, [sp, #0x80]
    e02c:      	str	xzr, [sp, #0x78]
    e030:      	strb	w9, [sp, #0x99]
    e034:      	ldrb	w8, [x8, #0xc]
    e038:      	mov	w27, w6
    e03c:      	mov	x21, x5
    e040:      	mov	x23, x4
    e044:      	cmp	w8, #0x0
    e048:      	mov	w8, #0x60               // =96
    e04c:      	cinc	w8, w8, eq
    e050:      	mov	x24, x3
    e054:      	mov	x22, x2
    e058:      	strb	w8, [sp, #0x9c]
    e05c:      	bl	0x6820 <iso14443a_crc_append@plt>
    e060:      	mov	w1, #0x3                // =3
    e064:      	mov	x0, x24
    e068:      	mov	w2, wzr
    e06c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    e070:      	tbnz	w0, #0x1f, 0xe120 <mf_enhanced_auth_static_s2+0x168>
    e074:      	mov	w1, #0xb                // =11
    e078:      	mov	x0, x24
    e07c:      	mov	w2, wzr
    e080:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    e084:      	tbnz	w0, #0x1f, 0xe12c <mf_enhanced_auth_static_s2+0x174>
    e088:      	add	x1, sp, #0x9c
    e08c:      	add	x3, sp, #0x1a8
    e090:      	mov	w2, #0x4                // =4
    e094:      	mov	w4, #0x108              // =264
    e098:      	mov	x0, x24
    e09c:      	mov	w5, wzr
    e0a0:      	bl	0x6be0 <nfc_initiator_transceive_bytes@plt>
    e0a4:      	tbnz	w0, #0x1f, 0xe138 <mf_enhanced_auth_static_s2+0x180>
    e0a8:      	mov	w1, #0xb                // =11
    e0ac:      	mov	w2, #0x1                // =1
    e0b0:      	mov	x0, x24
    e0b4:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    e0b8:      	tbnz	w0, #0x1f, 0xe144 <mf_enhanced_auth_static_s2+0x18c>
    e0bc:      	ldr	x8, [x22, #0x128]
    e0c0:      	lsl	x10, x19, #4
    e0c4:      	sub	x10, x10, x19
    e0c8:      	ldr	w9, [sp, #0x1a8]
    e0cc:      	stp	x10, x23, [sp, #0x40]
    e0d0:      	add	x8, x8, x10
    e0d4:      	ldrb	w10, [x8, #0xc]
    e0d8:      	rev	w9, w9
    e0dc:      	str	w9, [sp, #0x58]
    e0e0:      	stp	x20, x24, [sp, #0x60]
    e0e4:      	str	x21, [sp, #0x28]
    e0e8:      	stp	w26, w25, [sp, #0x34]
    e0ec:      	str	w27, [sp, #0x3c]
    e0f0:      	cbz	w10, 0xe188 <mf_enhanced_auth_static_s2+0x1d0>
    e0f4:      	ldrb	w10, [x8]
    e0f8:      	ldrb	w11, [x8, #0x1]
    e0fc:      	ldrb	w12, [x8, #0x2]
    e100:      	ldrb	w13, [x8, #0x3]
    e104:      	ldrb	w9, [x8, #0x4]
    e108:      	bfi	x11, x10, #8, #8
    e10c:      	bfi	x12, x11, #8, #16
    e110:      	bfi	x13, x12, #8, #24
    e114:      	bfi	x9, x13, #8, #56
    e118:      	add	x8, x8, #0x5
    e11c:      	b	0xe1b0 <mf_enhanced_auth_static_s2+0x1f8>
    e120:      	adrp	x1, 0x31000 <combrute+0x70>
    e124:      	add	x1, x1, #0xdad
    e128:      	b	0xe14c <mf_enhanced_auth_static_s2+0x194>
    e12c:      	adrp	x1, 0x31000 <combrute+0x70>
    e130:      	add	x1, x1, #0xec1
    e134:      	b	0xe14c <mf_enhanced_auth_static_s2+0x194>
    e138:      	adrp	x1, 0x31000 <combrute+0x70>
    e13c:      	add	x1, x1, #0xee6
    e140:      	b	0xe14c <mf_enhanced_auth_static_s2+0x194>
    e144:      	adrp	x1, 0x31000 <combrute+0x70>
    e148:      	add	x1, x1, #0xf0e
    e14c:      	mov	x0, x24
    e150:      	bl	0x6b50 <nfc_perror@plt>
    e154:      	mov	w0, #-0x1               // =-1
    e158:      	ldr	x8, [x20, #0x28]
    e15c:      	ldur	x9, [x29, #-0x60]
    e160:      	cmp	x8, x9
    e164:      	b.ne	0xf058 <mf_enhanced_auth_static_s2+0x10a0>
    e168:      	add	sp, sp, #0x2c0
    e16c:      	ldp	x29, x30, [sp, #0x50]
    e170:      	ldp	x20, x19, [sp, #0x40]
    e174:      	ldp	x22, x21, [sp, #0x30]
    e178:      	ldp	x24, x23, [sp, #0x20]
    e17c:      	ldp	x26, x25, [sp, #0x10]
    e180:      	ldp	x28, x27, [sp], #0x60
    e184:      	ret
    e188:      	ldrb	w10, [x8, #0x6]
    e18c:      	ldrb	w11, [x8, #0x7]
    e190:      	ldrb	w12, [x8, #0x8]
    e194:      	ldrb	w13, [x8, #0x9]
    e198:      	ldrb	w9, [x8, #0xa]
    e19c:      	bfi	x11, x10, #8, #8
    e1a0:      	bfi	x12, x11, #8, #16
    e1a4:      	bfi	x13, x12, #8, #24
    e1a8:      	bfi	x9, x13, #8, #56
    e1ac:      	add	x8, x8, #0xb
    e1b0:      	ldrb	w0, [x8]
    e1b4:      	ldrb	w10, [x29, #0x10]
    e1b8:      	mov	w20, #0xc8b0            // =51376
    e1bc:      	mov	w19, #0xe458            // =58456
    e1c0:      	bfi	x0, x9, #8, #56
    e1c4:      	str	w10, [sp, #0x24]
    e1c8:      	movk	w20, #0x3, lsl #16
    e1cc:      	movk	w19, #0x1, lsl #16
    e1d0:      	bl	0x6770 <crypto1_create@plt>
    e1d4:      	ldr	w8, [sp, #0x1a8]
    e1d8:      	ldr	w9, [x22, #0x144]
    e1dc:      	mov	w2, wzr
    e1e0:      	mov	x25, x0
    e1e4:      	rev	w8, w8
    e1e8:      	eor	w1, w9, w8
    e1ec:      	str	x22, [sp, #0x50]
    e1f0:      	bl	0x69f0 <crypto1_word@plt>
    e1f4:      	mov	x21, xzr
    e1f8:      	add	x22, sp, #0x74
    e1fc:      	add	x26, sp, #0x80
    e200:      	mov	w27, #0xd938            // =55608
    e204:      	add	x23, sp, #0x78
    e208:      	ldrb	w28, [x22, x21]
    e20c:      	mov	x0, x25
    e210:      	mov	w2, wzr
    e214:      	mov	w1, w28
    e218:      	bl	0x68f0 <crypto1_byte@plt>
    e21c:      	eor	w8, w0, w28
    e220:      	strb	w8, [x26, x21]
    e224:      	ldr	w8, [x25]
    e228:      	mov	w11, #0x22c0            // =8896
    e22c:      	movk	w11, #0xf, lsl #16
    e230:      	mov	w0, w28
    e234:      	and	x9, x8, #0xf
    e238:      	lsr	w9, w11, w9
    e23c:      	mov	w11, #0xc9c0            // =51648
    e240:      	ubfx	w10, w8, #4, #4
    e244:      	movk	w11, #0x6, lsl #16
    e248:      	lsr	w10, w11, w10
    e24c:      	and	w9, w9, #0x10
    e250:      	bfxil	w9, w10, #0, #4
    e254:      	ubfx	w10, w8, #8, #4
    e258:      	lsr	w10, w20, w10
    e25c:      	bfxil	w9, w10, #0, #3
    e260:      	ubfx	w10, w8, #12, #4
    e264:      	ubfx	w8, w8, #16, #4
    e268:      	lsr	w10, w19, w10
    e26c:      	bfxil	w9, w10, #0, #2
    e270:      	lsr	w8, w27, w8
    e274:      	bfxil	w9, w8, #0, #1
    e278:      	mov	w8, #0xe80a             // =59402
    e27c:      	movk	w8, #0xec57, lsl #16
    e280:      	lsr	w24, w8, w9
    e284:      	bl	0x6980 <oddparity@plt>
    e288:      	and	w8, w24, #0x1
    e28c:      	eor	w8, w8, w0
    e290:      	mov	w24, #0xe80a            // =59402
    e294:      	strb	w8, [x23, x21]
    e298:      	add	x21, x21, #0x1
    e29c:      	movk	w24, #0xec57, lsl #16
    e2a0:      	cmp	x21, #0x4
    e2a4:      	b.ne	0xe208 <mf_enhanced_auth_static_s2+0x250>
    e2a8:      	ldr	w0, [sp, #0x58]
    e2ac:      	mov	w1, #0x20               // =32
    e2b0:      	bl	0x6ae0 <prng_successor@plt>
    e2b4:      	add	x8, sp, #0x78
    e2b8:      	add	x9, sp, #0x80
    e2bc:      	mov	w27, w0
    e2c0:      	mov	x28, xzr
    e2c4:      	orr	x26, x8, #0x4
    e2c8:      	orr	x22, x9, #0x4
    e2cc:      	mov	w21, #0xd938            // =55608
    e2d0:      	mov	w1, #0x8                // =8
    e2d4:      	mov	w0, w27
    e2d8:      	bl	0x6ae0 <prng_successor@plt>
    e2dc:      	mov	w27, w0
    e2e0:      	mov	x0, x25
    e2e4:      	mov	w1, wzr
    e2e8:      	mov	w2, wzr
    e2ec:      	bl	0x68f0 <crypto1_byte@plt>
    e2f0:      	eor	w8, w0, w27
    e2f4:      	strb	w8, [x22, x28]
    e2f8:      	ldr	w8, [x25]
    e2fc:      	mov	w11, #0x22c0            // =8896
    e300:      	movk	w11, #0xf, lsl #16
    e304:      	mov	w0, w27
    e308:      	and	x9, x8, #0xf
    e30c:      	lsr	w9, w11, w9
    e310:      	mov	w11, #0xc9c0            // =51648
    e314:      	ubfx	w10, w8, #4, #4
    e318:      	movk	w11, #0x6, lsl #16
    e31c:      	lsr	w10, w11, w10
    e320:      	and	w9, w9, #0x10
    e324:      	bfxil	w9, w10, #0, #4
    e328:      	ubfx	w10, w8, #8, #4
    e32c:      	lsr	w10, w20, w10
    e330:      	bfxil	w9, w10, #0, #3
    e334:      	ubfx	w10, w8, #12, #4
    e338:      	ubfx	w8, w8, #16, #4
    e33c:      	lsr	w10, w19, w10
    e340:      	bfxil	w9, w10, #0, #2
    e344:      	lsr	w8, w21, w8
    e348:      	bfxil	w9, w8, #0, #1
    e34c:      	lsr	w23, w24, w9
    e350:      	bl	0x6980 <oddparity@plt>
    e354:      	and	w8, w23, #0x1
    e358:      	eor	w8, w8, w0
    e35c:      	strb	w8, [x26, x28]
    e360:      	add	x28, x28, #0x1
    e364:      	cmp	x28, #0x4
    e368:      	b.ne	0xe2d0 <mf_enhanced_auth_static_s2+0x318>
    e36c:      	ldr	x19, [sp, #0x68]
    e370:      	mov	w1, #0x4                // =4
    e374:      	mov	w2, wzr
    e378:      	mov	x0, x19
    e37c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    e380:      	tbnz	w0, #0x1f, 0xe51c <mf_enhanced_auth_static_s2+0x564>
    e384:      	add	x1, sp, #0x80
    e388:      	add	x3, sp, #0x78
    e38c:      	add	x4, sp, #0x1a8
    e390:      	add	x6, sp, #0xa0
    e394:      	mov	w2, #0x40               // =64
    e398:      	mov	w5, #0x108              // =264
    e39c:      	mov	x0, x19
    e3a0:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    e3a4:      	cmp	w0, #0x20
    e3a8:      	b.ne	0xec58 <mf_enhanced_auth_static_s2+0xca0>
    e3ac:      	mov	w1, #0x20               // =32
    e3b0:      	mov	w0, w27
    e3b4:      	bl	0x6ae0 <prng_successor@plt>
    e3b8:      	mov	w27, w0
    e3bc:      	mov	x0, x25
    e3c0:      	mov	w1, wzr
    e3c4:      	mov	w2, wzr
    e3c8:      	bl	0x69f0 <crypto1_word@plt>
    e3cc:      	ldrb	w8, [sp, #0x1a8]
    e3d0:      	ldrb	w9, [sp, #0x1a9]
    e3d4:      	ldrb	w10, [sp, #0x1aa]
    e3d8:      	ldrb	w11, [sp, #0x1ab]
    e3dc:      	bfi	x9, x8, #8, #8
    e3e0:      	bfi	x10, x9, #8, #16
    e3e4:      	bfi	x11, x10, #8, #24
    e3e8:      	mov	w8, w0
    e3ec:      	eor	x8, x11, x8
    e3f0:      	cmp	x8, w27, uxtw
    e3f4:      	b.ne	0xe7a4 <mf_enhanced_auth_static_s2+0x7ec>
    e3f8:      	mov	w24, #0xe80a            // =59402
    e3fc:      	mov	w20, #0x22c0            // =8896
    e400:      	mov	w19, #0xc9c0            // =51648
    e404:      	mov	w22, #0xc8b0            // =51376
    e408:      	mov	w26, #0xe458            // =58456
    e40c:      	mov	x21, xzr
    e410:      	mov	w27, #0xd938            // =55608
    e414:      	add	x28, sp, #0x88
    e418:      	movk	w24, #0xec57, lsl #16
    e41c:      	movk	w20, #0xf, lsl #16
    e420:      	movk	w19, #0x6, lsl #16
    e424:      	movk	w22, #0x3, lsl #16
    e428:      	movk	w26, #0x1, lsl #16
    e42c:      	mov	x0, x25
    e430:      	mov	w1, wzr
    e434:      	mov	w2, wzr
    e438:      	bl	0x68f0 <crypto1_byte@plt>
    e43c:      	add	x8, sp, #0x9c
    e440:      	ldrb	w8, [x8, x21]
    e444:      	add	x10, sp, #0x98
    e448:      	eor	w9, w8, w0
    e44c:      	strb	w9, [x10, x21]
    e450:      	ldr	w9, [x25]
    e454:      	mov	w0, w8
    e458:      	and	x10, x9, #0xf
    e45c:      	ubfx	w11, w9, #4, #4
    e460:      	lsr	w10, w20, w10
    e464:      	lsr	w11, w19, w11
    e468:      	and	w10, w10, #0x10
    e46c:      	bfxil	w10, w11, #0, #4
    e470:      	ubfx	w11, w9, #8, #4
    e474:      	lsr	w11, w22, w11
    e478:      	bfxil	w10, w11, #0, #3
    e47c:      	ubfx	w11, w9, #12, #4
    e480:      	ubfx	w9, w9, #16, #4
    e484:      	lsr	w11, w26, w11
    e488:      	bfxil	w10, w11, #0, #2
    e48c:      	lsr	w9, w27, w9
    e490:      	bfxil	w10, w9, #0, #1
    e494:      	lsr	w23, w24, w10
    e498:      	bl	0x6980 <oddparity@plt>
    e49c:      	and	w8, w23, #0x1
    e4a0:      	eor	w8, w8, w0
    e4a4:      	strb	w8, [x28, x21]
    e4a8:      	add	x21, x21, #0x1
    e4ac:      	cmp	x21, #0x4
    e4b0:      	b.ne	0xe42c <mf_enhanced_auth_static_s2+0x474>
    e4b4:      	ldr	x0, [sp, #0x68]
    e4b8:      	add	x1, sp, #0x98
    e4bc:      	add	x3, sp, #0x88
    e4c0:      	add	x4, sp, #0x1a8
    e4c4:      	add	x6, sp, #0xa0
    e4c8:      	mov	w2, #0x20               // =32
    e4cc:      	mov	w5, #0x108              // =264
    e4d0:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    e4d4:      	tbnz	w0, #0x1f, 0xec84 <mf_enhanced_auth_static_s2+0xccc>
    e4d8:      	ldr	x21, [sp, #0x50]
    e4dc:      	ldr	x9, [sp, #0x40]
    e4e0:      	ldr	x8, [x21, #0x128]
    e4e4:      	add	x8, x8, x9
    e4e8:      	ldrb	w9, [x8, #0xc]
    e4ec:      	cbz	w9, 0xe530 <mf_enhanced_auth_static_s2+0x578>
    e4f0:      	ldrb	w10, [x8]
    e4f4:      	ldrb	w11, [x8, #0x1]
    e4f8:      	ldrb	w12, [x8, #0x2]
    e4fc:      	ldrb	w13, [x8, #0x3]
    e500:      	ldrb	w9, [x8, #0x4]
    e504:      	bfi	x11, x10, #8, #8
    e508:      	bfi	x12, x11, #8, #16
    e50c:      	bfi	x13, x12, #8, #24
    e510:      	bfi	x9, x13, #8, #56
    e514:      	add	x8, x8, #0x5
    e518:      	b	0xe558 <mf_enhanced_auth_static_s2+0x5a0>
    e51c:      	adrp	x1, 0x31000 <combrute+0x70>
    e520:      	add	x1, x1, #0xdce
    e524:      	mov	x0, x19
    e528:      	bl	0x6b50 <nfc_perror@plt>
    e52c:      	b	0xec78 <mf_enhanced_auth_static_s2+0xcc0>
    e530:      	ldrb	w10, [x8, #0x6]
    e534:      	ldrb	w11, [x8, #0x7]
    e538:      	ldrb	w12, [x8, #0x8]
    e53c:      	ldrb	w13, [x8, #0x9]
    e540:      	ldrb	w9, [x8, #0xa]
    e544:      	bfi	x11, x10, #8, #8
    e548:      	bfi	x12, x11, #8, #16
    e54c:      	bfi	x13, x12, #8, #24
    e550:      	bfi	x9, x13, #8, #56
    e554:      	add	x8, x8, #0xb
    e558:      	ldrb	w0, [x8]
    e55c:      	bfi	x0, x9, #8, #56
    e560:      	bl	0x6770 <crypto1_create@plt>
    e564:      	ldr	w8, [sp, #0x1a8]
    e568:      	ldr	w9, [x21, #0x144]
    e56c:      	mov	w2, #0x1                // =1
    e570:      	mov	x25, x0
    e574:      	rev	w8, w8
    e578:      	eor	w1, w9, w8
    e57c:      	str	w8, [sp, #0x58]
    e580:      	bl	0x69f0 <crypto1_word@plt>
    e584:      	mov	w20, #0xc8b0            // =51376
    e588:      	mov	w19, #0xe458            // =58456
    e58c:      	mov	x21, xzr
    e590:      	add	x22, sp, #0x74
    e594:      	add	x26, sp, #0x80
    e598:      	mov	w27, #0xd938            // =55608
    e59c:      	add	x23, sp, #0x78
    e5a0:      	movk	w20, #0x3, lsl #16
    e5a4:      	movk	w19, #0x1, lsl #16
    e5a8:      	str	w0, [sp, #0x18]
    e5ac:      	ldrb	w28, [x22, x21]
    e5b0:      	mov	x0, x25
    e5b4:      	mov	w2, wzr
    e5b8:      	mov	w1, w28
    e5bc:      	bl	0x68f0 <crypto1_byte@plt>
    e5c0:      	eor	w8, w0, w28
    e5c4:      	strb	w8, [x26, x21]
    e5c8:      	ldr	w8, [x25]
    e5cc:      	mov	w11, #0x22c0            // =8896
    e5d0:      	movk	w11, #0xf, lsl #16
    e5d4:      	mov	w0, w28
    e5d8:      	and	x9, x8, #0xf
    e5dc:      	lsr	w9, w11, w9
    e5e0:      	mov	w11, #0xc9c0            // =51648
    e5e4:      	ubfx	w10, w8, #4, #4
    e5e8:      	movk	w11, #0x6, lsl #16
    e5ec:      	lsr	w10, w11, w10
    e5f0:      	and	w9, w9, #0x10
    e5f4:      	bfxil	w9, w10, #0, #4
    e5f8:      	ubfx	w10, w8, #8, #4
    e5fc:      	lsr	w10, w20, w10
    e600:      	bfxil	w9, w10, #0, #3
    e604:      	ubfx	w10, w8, #12, #4
    e608:      	ubfx	w8, w8, #16, #4
    e60c:      	lsr	w10, w19, w10
    e610:      	bfxil	w9, w10, #0, #2
    e614:      	lsr	w8, w27, w8
    e618:      	bfxil	w9, w8, #0, #1
    e61c:      	mov	w8, #0xe80a             // =59402
    e620:      	movk	w8, #0xec57, lsl #16
    e624:      	lsr	w24, w8, w9
    e628:      	bl	0x6980 <oddparity@plt>
    e62c:      	and	w8, w24, #0x1
    e630:      	eor	w8, w8, w0
    e634:      	mov	w24, #0xe80a            // =59402
    e638:      	strb	w8, [x23, x21]
    e63c:      	add	x21, x21, #0x1
    e640:      	movk	w24, #0xec57, lsl #16
    e644:      	cmp	x21, #0x4
    e648:      	b.ne	0xe5ac <mf_enhanced_auth_static_s2+0x5f4>
    e64c:      	ldr	w8, [sp, #0x58]
    e650:      	ldr	w9, [sp, #0x18]
    e654:      	mov	w1, #0x20               // =32
    e658:      	eor	w0, w9, w8
    e65c:      	bl	0x6ae0 <prng_successor@plt>
    e660:      	add	x8, sp, #0x78
    e664:      	add	x9, sp, #0x80
    e668:      	mov	w27, w0
    e66c:      	mov	x28, xzr
    e670:      	orr	x26, x8, #0x4
    e674:      	orr	x22, x9, #0x4
    e678:      	mov	w21, #0xd938            // =55608
    e67c:      	mov	w1, #0x8                // =8
    e680:      	mov	w0, w27
    e684:      	bl	0x6ae0 <prng_successor@plt>
    e688:      	mov	w27, w0
    e68c:      	mov	x0, x25
    e690:      	mov	w1, wzr
    e694:      	mov	w2, wzr
    e698:      	bl	0x68f0 <crypto1_byte@plt>
    e69c:      	eor	w8, w0, w27
    e6a0:      	strb	w8, [x22, x28]
    e6a4:      	ldr	w8, [x25]
    e6a8:      	mov	w11, #0x22c0            // =8896
    e6ac:      	movk	w11, #0xf, lsl #16
    e6b0:      	mov	w0, w27
    e6b4:      	and	x9, x8, #0xf
    e6b8:      	lsr	w9, w11, w9
    e6bc:      	mov	w11, #0xc9c0            // =51648
    e6c0:      	ubfx	w10, w8, #4, #4
    e6c4:      	movk	w11, #0x6, lsl #16
    e6c8:      	lsr	w10, w11, w10
    e6cc:      	and	w9, w9, #0x10
    e6d0:      	bfxil	w9, w10, #0, #4
    e6d4:      	ubfx	w10, w8, #8, #4
    e6d8:      	lsr	w10, w20, w10
    e6dc:      	bfxil	w9, w10, #0, #3
    e6e0:      	ubfx	w10, w8, #12, #4
    e6e4:      	ubfx	w8, w8, #16, #4
    e6e8:      	lsr	w10, w19, w10
    e6ec:      	bfxil	w9, w10, #0, #2
    e6f0:      	lsr	w8, w21, w8
    e6f4:      	bfxil	w9, w8, #0, #1
    e6f8:      	lsr	w23, w24, w9
    e6fc:      	bl	0x6980 <oddparity@plt>
    e700:      	and	w8, w23, #0x1
    e704:      	eor	w8, w8, w0
    e708:      	strb	w8, [x26, x28]
    e70c:      	add	x28, x28, #0x1
    e710:      	cmp	x28, #0x4
    e714:      	b.ne	0xe67c <mf_enhanced_auth_static_s2+0x6c4>
    e718:      	ldr	x21, [sp, #0x68]
    e71c:      	mov	w1, #0x4                // =4
    e720:      	mov	w2, wzr
    e724:      	mov	x0, x21
    e728:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    e72c:      	add	x1, sp, #0x80
    e730:      	add	x3, sp, #0x78
    e734:      	add	x4, sp, #0x1a8
    e738:      	add	x6, sp, #0xa0
    e73c:      	mov	w2, #0x40               // =64
    e740:      	mov	w5, #0x108              // =264
    e744:      	mov	x0, x21
    e748:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    e74c:      	ldr	x23, [sp, #0x48]
    e750:      	cmp	w0, #0x20
    e754:      	b.ne	0xec58 <mf_enhanced_auth_static_s2+0xca0>
    e758:      	mov	w1, #0x20               // =32
    e75c:      	mov	w0, w27
    e760:      	bl	0x6ae0 <prng_successor@plt>
    e764:      	ldrb	w8, [sp, #0x1a8]
    e768:      	ldrb	w9, [sp, #0x1a9]
    e76c:      	ldrb	w10, [sp, #0x1aa]
    e770:      	ldrb	w11, [sp, #0x1ab]
    e774:      	mov	w26, w0
    e778:      	bfi	x9, x8, #8, #8
    e77c:      	bfi	x10, x9, #8, #16
    e780:      	bfi	x11, x10, #8, #24
    e784:      	cmp	x11, w0, uxtw
    e788:      	mov	x0, x25
    e78c:      	mov	w1, wzr
    e790:      	mov	w2, wzr
    e794:      	cset	w21, eq
    e798:      	bl	0x69f0 <crypto1_word@plt>
    e79c:      	cmp	w0, w21
    e7a0:      	b.ne	0xe7bc <mf_enhanced_auth_static_s2+0x804>
    e7a4:      	adrp	x8, 0x38000
    e7a8:      	ldr	x8, [x8, #0xe20]
    e7ac:      	adrp	x0, 0x31000 <combrute+0x70>
    e7b0:      	add	x0, x0, #0xf4f
    e7b4:      	mov	w1, #0x2f               // =47
    e7b8:      	b	0xec6c <mf_enhanced_auth_static_s2+0xcb4>
    e7bc:      	ldr	w8, [sp, #0x3c]
    e7c0:      	and	w28, w8, #0xff
    e7c4:      	cmp	w28, #0x64
    e7c8:      	b.ne	0xec94 <mf_enhanced_auth_static_s2+0xcdc>
    e7cc:      	ldr	w8, [x23, #0xc]
    e7d0:      	mov	w27, #0x22c0            // =8896
    e7d4:      	mov	w20, #0xc9c0            // =51648
    e7d8:      	mov	w19, #0xc8b0            // =51376
    e7dc:      	mov	w24, #0xe458            // =58456
    e7e0:      	movk	w27, #0xf, lsl #16
    e7e4:      	movk	w20, #0x6, lsl #16
    e7e8:      	movk	w19, #0x3, lsl #16
    e7ec:      	movk	w24, #0x1, lsl #16
    e7f0:      	cbz	w8, 0xeca8 <mf_enhanced_auth_static_s2+0xcf0>
    e7f4:      	add	x8, sp, #0x78
    e7f8:      	add	x9, sp, #0x80
    e7fc:      	orr	x8, x8, #0x4
    e800:      	str	w28, [sp, #0xc]
    e804:      	add	x28, sp, #0x9c
    e808:      	add	x22, sp, #0x98
    e80c:      	str	x8, [sp, #0x18]
    e810:      	orr	x8, x9, #0x4
    e814:      	str	xzr, [sp, #0x58]
    e818:      	str	x8, [sp, #0x10]
    e81c:      	str	w26, [sp, #0x3c]
    e820:      	mov	x21, xzr
    e824:      	mov	w26, #0xd938            // =55608
    e828:      	add	x23, sp, #0x88
    e82c:      	mov	x0, x25
    e830:      	mov	w1, wzr
    e834:      	mov	w2, wzr
    e838:      	bl	0x68f0 <crypto1_byte@plt>
    e83c:      	ldrb	w8, [x28, x21]
    e840:      	eor	w9, w8, w0
    e844:      	strb	w9, [x22, x21]
    e848:      	ldr	w9, [x25]
    e84c:      	mov	w0, w8
    e850:      	and	x10, x9, #0xf
    e854:      	ubfx	w11, w9, #4, #4
    e858:      	lsr	w10, w27, w10
    e85c:      	lsr	w11, w20, w11
    e860:      	and	w10, w10, #0x10
    e864:      	bfxil	w10, w11, #0, #4
    e868:      	ubfx	w11, w9, #8, #4
    e86c:      	lsr	w11, w19, w11
    e870:      	bfxil	w10, w11, #0, #3
    e874:      	ubfx	w11, w9, #12, #4
    e878:      	ubfx	w9, w9, #16, #4
    e87c:      	lsr	w11, w24, w11
    e880:      	bfxil	w10, w11, #0, #2
    e884:      	lsr	w9, w26, w9
    e888:      	bfxil	w10, w9, #0, #1
    e88c:      	mov	w9, #0xe80a             // =59402
    e890:      	movk	w9, #0xec57, lsl #16
    e894:      	lsr	w22, w9, w10
    e898:      	bl	0x6980 <oddparity@plt>
    e89c:      	and	w8, w22, #0x1
    e8a0:      	eor	w8, w8, w0
    e8a4:      	strb	w8, [x23, x21]
    e8a8:      	add	x21, x21, #0x1
    e8ac:      	add	x22, sp, #0x98
    e8b0:      	cmp	x21, #0x4
    e8b4:      	b.ne	0xe82c <mf_enhanced_auth_static_s2+0x874>
    e8b8:      	ldr	x0, [sp, #0x68]
    e8bc:      	add	x1, sp, #0x98
    e8c0:      	add	x3, sp, #0x88
    e8c4:      	add	x4, sp, #0x1a8
    e8c8:      	add	x6, sp, #0xa0
    e8cc:      	mov	w2, #0x20               // =32
    e8d0:      	mov	w5, #0x108              // =264
    e8d4:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    e8d8:      	tbnz	w0, #0x1f, 0xec84 <mf_enhanced_auth_static_s2+0xccc>
    e8dc:      	ldr	x20, [sp, #0x50]
    e8e0:      	ldr	x9, [sp, #0x40]
    e8e4:      	ldr	x8, [x20, #0x128]
    e8e8:      	add	x8, x8, x9
    e8ec:      	ldrb	w9, [x8, #0xc]
    e8f0:      	cbz	w9, 0xe920 <mf_enhanced_auth_static_s2+0x968>
    e8f4:      	ldrb	w10, [x8]
    e8f8:      	ldrb	w11, [x8, #0x1]
    e8fc:      	ldrb	w12, [x8, #0x2]
    e900:      	ldrb	w13, [x8, #0x3]
    e904:      	ldrb	w9, [x8, #0x4]
    e908:      	bfi	x11, x10, #8, #8
    e90c:      	bfi	x12, x11, #8, #16
    e910:      	bfi	x13, x12, #8, #24
    e914:      	bfi	x9, x13, #8, #56
    e918:      	add	x8, x8, #0x5
    e91c:      	b	0xe948 <mf_enhanced_auth_static_s2+0x990>
    e920:      	ldrb	w10, [x8, #0x6]
    e924:      	ldrb	w11, [x8, #0x7]
    e928:      	ldrb	w12, [x8, #0x8]
    e92c:      	ldrb	w13, [x8, #0x9]
    e930:      	ldrb	w9, [x8, #0xa]
    e934:      	bfi	x11, x10, #8, #8
    e938:      	bfi	x12, x11, #8, #16
    e93c:      	bfi	x13, x12, #8, #24
    e940:      	bfi	x9, x13, #8, #56
    e944:      	add	x8, x8, #0xb
    e948:      	ldrb	w0, [x8]
    e94c:      	ldr	x19, [sp, #0x48]
    e950:      	ldr	w22, [sp, #0x3c]
    e954:      	bfi	x0, x9, #8, #56
    e958:      	bl	0x6770 <crypto1_create@plt>
    e95c:      	ldr	w8, [sp, #0x1a8]
    e960:      	ldr	w9, [x20, #0x144]
    e964:      	mov	w2, #0x1                // =1
    e968:      	mov	x25, x0
    e96c:      	rev	w21, w8
    e970:      	eor	w1, w9, w21
    e974:      	bl	0x69f0 <crypto1_word@plt>
    e978:      	eor	w23, w0, w21
    e97c:      	mov	w0, #0x20000            // =131072
    e980:      	bl	0x6bb0 <malloc@plt>
    e984:      	cbz	x0, 0xe9fc <mf_enhanced_auth_static_s2+0xa44>
    e988:      	mov	w9, #0x1                // =1
    e98c:      	mov	w8, #0x1                // =1
    e990:      	and	w10, w8, #0xffff
    e994:      	ubfx	w11, w8, #8, #8
    e998:      	bfi	w11, w8, #8, #8
    e99c:      	eor	w13, w10, w10, lsr #2
    e9a0:      	and	w12, w9, #0xffff
    e9a4:      	strh	w9, [x0, w11, uxtw #1]
    e9a8:      	eor	w9, w13, w10, lsr #3
    e9ac:      	ubfx	w8, w8, #1, #15
    e9b0:      	eor	w10, w9, w10, lsr #5
    e9b4:      	add	w9, w12, #0x1
    e9b8:      	bfi	w8, w10, #15, #16
    e9bc:      	tbz	w9, #0x10, 0xe990 <mf_enhanced_auth_static_s2+0x9d8>
    e9c0:      	lsr	w8, w23, #16
    e9c4:      	ldrh	w8, [x0, w8, uxtw #1]
    e9c8:      	and	w9, w23, #0xffff
    e9cc:      	ldrh	w9, [x0, w9, uxtw #1]
    e9d0:      	eor	w8, w8, #0xffff
    e9d4:      	add	w8, w9, w8
    e9d8:      	mov	w9, #0x8001             // =32769
    e9dc:      	movk	w9, #0x8000, lsl #16
    e9e0:      	umull	x9, w8, w9
    e9e4:      	lsr	x9, x9, #47
    e9e8:      	sub	w9, w9, w9, lsl #16
    e9ec:      	add	w21, w8, w9
    e9f0:      	bl	0x6c60 <free@plt>
    e9f4:      	cmp	w21, #0x10
    e9f8:      	b.ne	0xefcc <mf_enhanced_auth_static_s2+0x1014>
    e9fc:      	mov	w0, w22
    ea00:      	mov	w1, w23
    ea04:      	bl	0x6b10 <nonce_distance@plt>
    ea08:      	ldr	x8, [x19]
    ea0c:      	ldr	x9, [sp, #0x58]
    ea10:      	mov	w26, #0xe458            // =58456
    ea14:      	mov	x21, xzr
    ea18:      	movk	w26, #0x1, lsl #16
    ea1c:      	add	x20, sp, #0x80
    ea20:      	add	x28, sp, #0x78
    ea24:      	mov	w24, #0xd938            // =55608
    ea28:      	add	x19, sp, #0x74
    ea2c:      	str	w0, [x8, x9, lsl #2]
    ea30:      	ldrb	w27, [x19, x21]
    ea34:      	mov	x0, x25
    ea38:      	mov	w2, wzr
    ea3c:      	mov	w1, w27
    ea40:      	bl	0x68f0 <crypto1_byte@plt>
    ea44:      	eor	w8, w0, w27
    ea48:      	strb	w8, [x20, x21]
    ea4c:      	ldr	w8, [x25]
    ea50:      	mov	w11, #0x22c0            // =8896
    ea54:      	movk	w11, #0xf, lsl #16
    ea58:      	mov	w0, w27
    ea5c:      	and	x9, x8, #0xf
    ea60:      	lsr	w9, w11, w9
    ea64:      	mov	w11, #0xc9c0            // =51648
    ea68:      	ubfx	w10, w8, #4, #4
    ea6c:      	movk	w11, #0x6, lsl #16
    ea70:      	lsr	w10, w11, w10
    ea74:      	and	w9, w9, #0x10
    ea78:      	mov	w11, #0xc8b0            // =51376
    ea7c:      	bfxil	w9, w10, #0, #4
    ea80:      	ubfx	w10, w8, #8, #4
    ea84:      	movk	w11, #0x3, lsl #16
    ea88:      	lsr	w10, w11, w10
    ea8c:      	bfxil	w9, w10, #0, #3
    ea90:      	ubfx	w10, w8, #12, #4
    ea94:      	ubfx	w8, w8, #16, #4
    ea98:      	lsr	w10, w26, w10
    ea9c:      	bfxil	w9, w10, #0, #2
    eaa0:      	lsr	w8, w24, w8
    eaa4:      	bfxil	w9, w8, #0, #1
    eaa8:      	mov	w8, #0xe80a             // =59402
    eaac:      	movk	w8, #0xec57, lsl #16
    eab0:      	lsr	w22, w8, w9
    eab4:      	bl	0x6980 <oddparity@plt>
    eab8:      	and	w8, w22, #0x1
    eabc:      	eor	w8, w8, w0
    eac0:      	strb	w8, [x28, x21]
    eac4:      	add	x21, x21, #0x1
    eac8:      	cmp	x21, #0x4
    eacc:      	b.ne	0xea30 <mf_enhanced_auth_static_s2+0xa78>
    ead0:      	mov	w1, #0x20               // =32
    ead4:      	mov	w0, w23
    ead8:      	bl	0x6ae0 <prng_successor@plt>
    eadc:      	ldp	x23, x28, [sp, #0x10]
    eae0:      	mov	w27, #0x22c0            // =8896
    eae4:      	mov	w20, #0xc9c0            // =51648
    eae8:      	mov	w19, #0xc8b0            // =51376
    eaec:      	mov	w24, #0xe458            // =58456
    eaf0:      	mov	w26, w0
    eaf4:      	mov	x21, xzr
    eaf8:      	movk	w27, #0xf, lsl #16
    eafc:      	movk	w20, #0x6, lsl #16
    eb00:      	movk	w19, #0x3, lsl #16
    eb04:      	movk	w24, #0x1, lsl #16
    eb08:      	mov	w1, #0x8                // =8
    eb0c:      	mov	w0, w26
    eb10:      	bl	0x6ae0 <prng_successor@plt>
    eb14:      	mov	w26, w0
    eb18:      	mov	x0, x25
    eb1c:      	mov	w1, wzr
    eb20:      	mov	w2, wzr
    eb24:      	bl	0x68f0 <crypto1_byte@plt>
    eb28:      	eor	w8, w0, w26
    eb2c:      	strb	w8, [x23, x21]
    eb30:      	ldr	w8, [x25]
    eb34:      	mov	w0, w26
    eb38:      	and	x9, x8, #0xf
    eb3c:      	ubfx	w10, w8, #4, #4
    eb40:      	lsr	w9, w27, w9
    eb44:      	lsr	w10, w20, w10
    eb48:      	and	w9, w9, #0x10
    eb4c:      	bfxil	w9, w10, #0, #4
    eb50:      	ubfx	w10, w8, #8, #4
    eb54:      	lsr	w10, w19, w10
    eb58:      	bfxil	w9, w10, #0, #3
    eb5c:      	ubfx	w10, w8, #12, #4
    eb60:      	lsr	w10, w24, w10
    eb64:      	ubfx	w8, w8, #16, #4
    eb68:      	bfxil	w9, w10, #0, #2
    eb6c:      	mov	w10, #0xd938            // =55608
    eb70:      	lsr	w8, w10, w8
    eb74:      	bfxil	w9, w8, #0, #1
    eb78:      	mov	w8, #0xe80a             // =59402
    eb7c:      	movk	w8, #0xec57, lsl #16
    eb80:      	lsr	w22, w8, w9
    eb84:      	bl	0x6980 <oddparity@plt>
    eb88:      	and	w8, w22, #0x1
    eb8c:      	eor	w8, w8, w0
    eb90:      	strb	w8, [x28, x21]
    eb94:      	add	x21, x21, #0x1
    eb98:      	cmp	x21, #0x4
    eb9c:      	b.ne	0xeb08 <mf_enhanced_auth_static_s2+0xb50>
    eba0:      	ldr	x21, [sp, #0x68]
    eba4:      	mov	w1, #0x4                // =4
    eba8:      	mov	w2, wzr
    ebac:      	mov	x0, x21
    ebb0:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    ebb4:      	add	x1, sp, #0x80
    ebb8:      	add	x3, sp, #0x78
    ebbc:      	add	x4, sp, #0x1a8
    ebc0:      	add	x6, sp, #0xa0
    ebc4:      	mov	w2, #0x40               // =64
    ebc8:      	mov	w5, #0x108              // =264
    ebcc:      	mov	x0, x21
    ebd0:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    ebd4:      	cmp	w0, #0x20
    ebd8:      	add	x28, sp, #0x9c
    ebdc:      	b.ne	0xec58 <mf_enhanced_auth_static_s2+0xca0>
    ebe0:      	mov	w1, #0x20               // =32
    ebe4:      	mov	w0, w26
    ebe8:      	bl	0x6ae0 <prng_successor@plt>
    ebec:      	mov	w26, w0
    ebf0:      	mov	x0, x25
    ebf4:      	mov	w1, wzr
    ebf8:      	mov	w2, wzr
    ebfc:      	bl	0x69f0 <crypto1_word@plt>
    ec00:      	ldrb	w8, [sp, #0x1a8]
    ec04:      	ldrb	w9, [sp, #0x1a9]
    ec08:      	ldrb	w10, [sp, #0x1aa]
    ec0c:      	ldrb	w11, [sp, #0x1ab]
    ec10:      	bfi	x9, x8, #8, #8
    ec14:      	bfi	x10, x9, #8, #16
    ec18:      	bfi	x11, x10, #8, #24
    ec1c:      	mov	w8, w0
    ec20:      	eor	x8, x11, x8
    ec24:      	cmp	x8, w26, uxtw
    ec28:      	b.ne	0xe7a4 <mf_enhanced_auth_static_s2+0x7ec>
    ec2c:      	ldr	x23, [sp, #0x48]
    ec30:      	ldr	x8, [sp, #0x58]
    ec34:      	add	x22, sp, #0x98
    ec38:      	ldr	w21, [x23, #0xc]
    ec3c:      	add	x8, x8, #0x1
    ec40:      	str	x8, [sp, #0x58]
    ec44:      	cmp	x8, x21
    ec48:      	b.lo	0xe81c <mf_enhanced_auth_static_s2+0x864>
    ec4c:      	ldr	w28, [sp, #0xc]
    ec50:      	mov	w19, w26
    ec54:      	b	0xecb0 <mf_enhanced_auth_static_s2+0xcf8>
    ec58:      	adrp	x8, 0x38000
    ec5c:      	ldr	x8, [x8, #0xe20]
    ec60:      	adrp	x0, 0x31000 <combrute+0x70>
    ec64:      	add	x0, x0, #0xf2b
    ec68:      	mov	w1, #0x23               // =35
    ec6c:      	add	x3, x8, #0x130
    ec70:      	mov	w2, #0x1                // =1
    ec74:      	bl	0x6c40 <fwrite@plt>
    ec78:      	mov	w0, #-0x1               // =-1
    ec7c:      	ldr	x20, [sp, #0x60]
    ec80:      	b	0xe158 <mf_enhanced_auth_static_s2+0x1a0>
    ec84:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    ec88:      	add	x0, x0, #0xd99
    ec8c:      	bl	0x6a10 <puts@plt>
    ec90:      	b	0xec78 <mf_enhanced_auth_static_s2+0xcc0>
    ec94:      	mov	w24, #0xe458            // =58456
    ec98:      	movk	w24, #0x1, lsl #16
    ec9c:      	cmp	w28, #0x72
    eca0:      	b.eq	0xecf4 <mf_enhanced_auth_static_s2+0xd3c>
    eca4:      	b	0xf024 <mf_enhanced_auth_static_s2+0x106c>
    eca8:      	mov	w19, w26
    ecac:      	mov	w21, wzr
    ecb0:      	ldr	x26, [x23]
    ecb4:      	adrp	x3, 0x38000
    ecb8:      	ldr	x3, [x3, #0xff8]
    ecbc:      	cmp	w21, #0x0
    ecc0:      	mov	w1, w21
    ecc4:      	mov	w2, #0x4                // =4
    ecc8:      	mov	x0, x26
    eccc:      	cinc	w22, w21, lt
    ecd0:      	bl	0x66f0 <qsort@plt>
    ecd4:      	and	w8, w21, #0x1
    ecd8:      	add	w8, w8, w22, asr #1
    ecdc:      	sub	w8, w8, #0x1
    ece0:      	ldr	w8, [x26, w8, sxtw #2]
    ece4:      	mov	w26, w19
    ece8:      	str	w8, [x23, #0x8]
    ecec:      	cmp	w28, #0x72
    ecf0:      	b.ne	0xf024 <mf_enhanced_auth_static_s2+0x106c>
    ecf4:      	ldr	w8, [sp, #0x38]
    ecf8:      	add	x0, sp, #0x9c
    ecfc:      	mov	w1, #0x2                // =2
    ed00:      	str	w26, [sp, #0x3c]
    ed04:      	tst	w8, #0x1
    ed08:      	mov	w8, #0x60               // =96
    ed0c:      	cinc	w8, w8, eq
    ed10:      	strb	w8, [sp, #0x9c]
    ed14:      	ldr	w8, [sp, #0x34]
    ed18:      	strb	w8, [sp, #0x9d]
    ed1c:      	bl	0x6820 <iso14443a_crc_append@plt>
    ed20:      	mov	w21, #0xc8b0            // =51376
    ed24:      	mov	w19, #0xc9c0            // =51648
    ed28:      	mov	w20, #0x22c0            // =8896
    ed2c:      	mov	w27, #0xe80a            // =59402
    ed30:      	mov	x22, xzr
    ed34:      	add	x26, sp, #0x98
    ed38:      	mov	w28, #0xd938            // =55608
    ed3c:      	add	x23, sp, #0x88
    ed40:      	movk	w21, #0x3, lsl #16
    ed44:      	movk	w19, #0x6, lsl #16
    ed48:      	movk	w20, #0xf, lsl #16
    ed4c:      	movk	w27, #0xec57, lsl #16
    ed50:      	mov	x0, x25
    ed54:      	mov	w1, wzr
    ed58:      	mov	w2, wzr
    ed5c:      	bl	0x68f0 <crypto1_byte@plt>
    ed60:      	add	x8, sp, #0x9c
    ed64:      	ldrb	w8, [x8, x22]
    ed68:      	eor	w9, w8, w0
    ed6c:      	strb	w9, [x26, x22]
    ed70:      	ldr	w9, [x25]
    ed74:      	mov	w0, w8
    ed78:      	and	x10, x9, #0xf
    ed7c:      	ubfx	w11, w9, #4, #4
    ed80:      	lsr	w10, w20, w10
    ed84:      	lsr	w11, w19, w11
    ed88:      	and	w10, w10, #0x10
    ed8c:      	bfxil	w10, w11, #0, #4
    ed90:      	ubfx	w11, w9, #8, #4
    ed94:      	lsr	w11, w21, w11
    ed98:      	bfxil	w10, w11, #0, #3
    ed9c:      	ubfx	w11, w9, #12, #4
    eda0:      	ubfx	w9, w9, #16, #4
    eda4:      	lsr	w11, w24, w11
    eda8:      	bfxil	w10, w11, #0, #2
    edac:      	lsr	w9, w28, w9
    edb0:      	bfxil	w10, w9, #0, #1
    edb4:      	lsr	w24, w27, w10
    edb8:      	bl	0x6980 <oddparity@plt>
    edbc:      	and	w8, w24, #0x1
    edc0:      	eor	w8, w8, w0
    edc4:      	mov	w24, #0xe458            // =58456
    edc8:      	strb	w8, [x23, x22]
    edcc:      	add	x22, x22, #0x1
    edd0:      	movk	w24, #0x1, lsl #16
    edd4:      	cmp	x22, #0x4
    edd8:      	b.ne	0xed50 <mf_enhanced_auth_static_s2+0xd98>
    eddc:      	ldr	x19, [sp, #0x68]
    ede0:      	add	x1, sp, #0x98
    ede4:      	add	x3, sp, #0x88
    ede8:      	add	x4, sp, #0x1a8
    edec:      	add	x6, sp, #0xa0
    edf0:      	mov	w2, #0x20               // =32
    edf4:      	mov	w5, #0x108              // =264
    edf8:      	mov	x0, x19
    edfc:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    ee00:      	ldr	x20, [sp, #0x60]
    ee04:      	tbnz	w0, #0x1f, 0xef88 <mf_enhanced_auth_static_s2+0xfd0>
    ee08:      	mov	w1, #0x4                // =4
    ee0c:      	mov	w2, #0x1                // =1
    ee10:      	mov	x0, x19
    ee14:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    ee18:      	tbnz	w0, #0x1f, 0xefac <mf_enhanced_auth_static_s2+0xff4>
    ee1c:      	mov	w1, #0x3                // =3
    ee20:      	mov	w2, #0x1                // =1
    ee24:      	mov	x0, x19
    ee28:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    ee2c:      	tbnz	w0, #0x1f, 0xefbc <mf_enhanced_auth_static_s2+0x1004>
    ee30:      	ldrb	w8, [sp, #0x1a9]
    ee34:      	ldrb	w0, [sp, #0x1a8]
    ee38:      	ldrb	w9, [sp, #0x1aa]
    ee3c:      	ldrb	w19, [sp, #0x1ab]
    ee40:      	bfi	w8, w0, #8, #24
    ee44:      	bfi	w9, w8, #8, #24
    ee48:      	bfi	w19, w9, #8, #24
    ee4c:      	bl	0x6980 <oddparity@plt>
    ee50:      	ldrb	w8, [sp, #0xa0]
    ee54:      	ldr	x20, [sp, #0x48]
    ee58:      	cmp	w8, w0, uxtb
    ee5c:      	cset	w8, ne
    ee60:      	strb	w8, [x20, #0x14]
    ee64:      	ldrb	w0, [sp, #0x1a9]
    ee68:      	bl	0x6980 <oddparity@plt>
    ee6c:      	ldrb	w8, [sp, #0xa1]
    ee70:      	cmp	w8, w0, uxtb
    ee74:      	cset	w8, ne
    ee78:      	strb	w8, [x20, #0x15]
    ee7c:      	ldrb	w0, [sp, #0x1aa]
    ee80:      	bl	0x6980 <oddparity@plt>
    ee84:      	ldrb	w8, [sp, #0xa2]
    ee88:      	ldr	w10, [sp, #0x24]
    ee8c:      	mov	w9, #0x40               // =64
    ee90:      	cmp	w8, w0, uxtb
    ee94:      	ldr	w0, [sp, #0x3c]
    ee98:      	cset	w8, ne
    ee9c:      	tst	w10, #0x1
    eea0:      	cinc	w1, w9, ne
    eea4:      	strb	w8, [x20, #0x16]
    eea8:      	bl	0x6ae0 <prng_successor@plt>
    eeac:      	eor	w22, w0, w19
    eeb0:      	adrp	x19, 0x38000
    eeb4:      	ldr	x19, [x19, #0xe20]
    eeb8:      	mov	w21, w0
    eebc:      	add	x0, x19, #0x98
    eec0:      	bl	0x6830 <fflush@plt>
    eec4:      	ldr	x8, [sp, #0x50]
    eec8:      	mov	w0, w22
    eecc:      	ldr	w8, [x8, #0x144]
    eed0:      	eor	w1, w8, w21
    eed4:      	bl	0x6850 <lfsr_recovery32@plt>
    eed8:      	ldr	x28, [sp, #0x28]
    eedc:      	mov	w24, #0x1759            // =5977
    eee0:      	mov	x22, x0
    eee4:      	movk	w24, #0xd1b7, lsl #16
    eee8:      	ldr	w20, [x28, #0x8]
    eeec:      	mov	w26, #0x2710            // =10000
    eef0:      	mov	x23, x0
    eef4:      	ldr	w8, [x23]
    eef8:      	cbnz	w8, 0xef3c <mf_enhanced_auth_static_s2+0xf84>
    eefc:      	ldr	w8, [x23, #0x4]
    ef00:      	cbnz	w8, 0xef3c <mf_enhanced_auth_static_s2+0xf84>
    ef04:      	b	0xefe4 <mf_enhanced_auth_static_s2+0x102c>
    ef08:      	ldr	x0, [x28]
    ef0c:      	add	w8, w8, w26
    ef10:      	lsl	x1, x8, #3
    ef14:      	str	w8, [x28, #0x8]
    ef18:      	bl	0x6580 <realloc@plt>
    ef1c:      	str	x0, [x28]
    ef20:      	cbz	x0, 0xf044 <mf_enhanced_auth_static_s2+0x108c>
    ef24:      	ldr	x8, [sp, #0x90]
    ef28:      	add	x23, x23, #0x8
    ef2c:      	str	x8, [x0, w20, uxtw #3]
    ef30:      	add	w20, w20, #0x1
    ef34:      	ldr	w8, [x23]
    ef38:      	cbz	w8, 0xeefc <mf_enhanced_auth_static_s2+0xf44>
    ef3c:      	ldr	x8, [sp, #0x50]
    ef40:      	umull	x9, w20, w24
    ef44:      	lsr	x9, x9, #45
    ef48:      	mov	x0, x23
    ef4c:      	ldr	w8, [x8, #0x144]
    ef50:      	mov	w2, wzr
    ef54:      	mul	w27, w9, w26
    ef58:      	eor	w1, w8, w21
    ef5c:      	bl	0x6c20 <lfsr_rollback_word@plt>
    ef60:      	add	x1, sp, #0x90
    ef64:      	mov	x0, x23
    ef68:      	bl	0x65a0 <crypto1_get_lfsr@plt>
    ef6c:      	ldr	w8, [x28, #0x8]
    ef70:      	cmp	w27, w20
    ef74:      	b.eq	0xef08 <mf_enhanced_auth_static_s2+0xf50>
    ef78:      	cmp	w20, w8
    ef7c:      	b.hs	0xef08 <mf_enhanced_auth_static_s2+0xf50>
    ef80:      	ldr	x0, [x28]
    ef84:      	b	0xef24 <mf_enhanced_auth_static_s2+0xf6c>
    ef88:      	adrp	x8, 0x38000
    ef8c:      	ldr	x8, [x8, #0xe20]
    ef90:      	adrp	x0, 0x31000 <combrute+0x70>
    ef94:      	add	x0, x0, #0xf7f
    ef98:      	mov	w1, #0x2b               // =43
    ef9c:      	add	x3, x8, #0x130
    efa0:      	mov	w2, #0x1                // =1
    efa4:      	bl	0x6c40 <fwrite@plt>
    efa8:      	b	0xe154 <mf_enhanced_auth_static_s2+0x19c>
    efac:      	adrp	x1, 0x31000 <combrute+0x70>
    efb0:      	add	x1, x1, #0xfab
    efb4:      	mov	x0, x19
    efb8:      	b	0xe150 <mf_enhanced_auth_static_s2+0x198>
    efbc:      	adrp	x1, 0x31000 <combrute+0x70>
    efc0:      	add	x1, x1, #0xfd9
    efc4:      	mov	x0, x19
    efc8:      	b	0xe150 <mf_enhanced_auth_static_s2+0x198>
    efcc:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    efd0:      	add	x0, x0, #0xd71
    efd4:      	bl	0x6a10 <puts@plt>
    efd8:      	mov	w0, #0x7961             // =31073
    efdc:      	movk	w0, #0xfffe, lsl #16
    efe0:      	b	0xec7c <mf_enhanced_auth_static_s2+0xcc4>
    efe4:      	mov	x0, x22
    efe8:      	bl	0x6c60 <free@plt>
    efec:      	mov	w1, #0x2                // =2
    eff0:      	mov	w0, w21
    eff4:      	bl	0x6ae0 <prng_successor@plt>
    eff8:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    effc:      	add	x0, x0, #0xc78
    f000:      	bl	0x6a10 <puts@plt>
    f004:      	cbz	w20, 0xf024 <mf_enhanced_auth_static_s2+0x106c>
    f008:      	ldr	x0, [x28]
    f00c:      	mov	w8, w20
    f010:      	lsl	x1, x8, #3
    f014:      	str	w20, [x28, #0x8]
    f018:      	bl	0x6580 <realloc@plt>
    f01c:      	str	x0, [x28]
    f020:      	cbz	x0, 0xf044 <mf_enhanced_auth_static_s2+0x108c>
    f024:      	mov	x0, x25
    f028:      	bl	0x68a0 <crypto1_destroy@plt>
    f02c:      	adrp	x8, 0x38000
    f030:      	ldr	x8, [x8, #0xe20]
    f034:      	add	x0, x8, #0x98
    f038:      	bl	0x6830 <fflush@plt>
    f03c:      	mov	w0, wzr
    f040:      	b	0xec7c <mf_enhanced_auth_static_s2+0xcc4>
    f044:      	adrp	x0, 0x32000 <OddByteParity+0x678>
    f048:      	add	x3, x19, #0x130
    f04c:      	add	x0, x0, #0x2dc
    f050:      	mov	w1, #0x33               // =51
    f054:      	b	0xec70 <mf_enhanced_auth_static_s2+0xcb8>
    f058:      	bl	0x6860 <__stack_chk_fail@plt>
