
apk_x/lib/arm64-v8a/libmfoc.so:	file format elf64-littleaarch64

Disassembly of section .text:

000000000000c0c8 <mf_enhanced_auth_static>:
    c0c8:      	stp	x28, x27, [sp, #-0x60]!
    c0cc:      	stp	x26, x25, [sp, #0x10]
    c0d0:      	stp	x24, x23, [sp, #0x20]
    c0d4:      	stp	x22, x21, [sp, #0x30]
    c0d8:      	stp	x20, x19, [sp, #0x40]
    c0dc:      	stp	x29, x30, [sp, #0x50]
    c0e0:      	add	x29, sp, #0x50
    c0e4:      	sub	sp, sp, #0x2c0
    c0e8:      	mrs	x21, TPIDR_EL0
    c0ec:      	ldr	x8, [x21, #0x28]
    c0f0:      	sxtw	x19, w0
    c0f4:      	sbfiz	x9, x0, #4, #32
    c0f8:      	sub	x9, x9, x19
    c0fc:      	stur	x8, [x29, #-0x60]
    c100:      	str	wzr, [sp, #0x74]
    c104:      	strb	wzr, [sp, #0x9c]
    c108:      	ldr	x8, [x2, #0x128]
    c10c:      	mov	w26, w1
    c110:      	add	x0, sp, #0x9c
    c114:      	mov	w1, #0x2                // =2
    c118:      	add	x8, x8, x9
    c11c:      	ldrb	w9, [x8, #0xe]
    c120:      	strh	wzr, [sp, #0x9e]
    c124:      	strb	wzr, [sp, #0x98]
    c128:      	mov	w25, w7
    c12c:      	strb	w9, [sp, #0x9d]
    c130:      	ldrb	w9, [x8, #0xe]
    c134:      	strh	wzr, [sp, #0x9a]
    c138:      	stp	xzr, xzr, [sp, #0x80]
    c13c:      	str	xzr, [sp, #0x78]
    c140:      	strb	w9, [sp, #0x99]
    c144:      	ldrb	w8, [x8, #0xc]
    c148:      	mov	w27, w6
    c14c:      	mov	x20, x5
    c150:      	mov	x23, x4
    c154:      	cmp	w8, #0x0
    c158:      	mov	w8, #0x60               // =96
    c15c:      	cinc	w8, w8, eq
    c160:      	mov	x24, x3
    c164:      	mov	x22, x2
    c168:      	strb	w8, [sp, #0x9c]
    c16c:      	bl	0x6820 <iso14443a_crc_append@plt>
    c170:      	mov	w1, #0x3                // =3
    c174:      	mov	x0, x24
    c178:      	mov	w2, wzr
    c17c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    c180:      	tbnz	w0, #0x1f, 0xc244 <mf_enhanced_auth_static+0x17c>
    c184:      	mov	w1, #0xb                // =11
    c188:      	mov	x0, x24
    c18c:      	mov	w2, wzr
    c190:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    c194:      	tbnz	w0, #0x1f, 0xc250 <mf_enhanced_auth_static+0x188>
    c198:      	add	x1, sp, #0x9c
    c19c:      	add	x3, sp, #0x1a8
    c1a0:      	mov	w2, #0x4                // =4
    c1a4:      	mov	w4, #0x108              // =264
    c1a8:      	mov	x0, x24
    c1ac:      	mov	w5, wzr
    c1b0:      	bl	0x6be0 <nfc_initiator_transceive_bytes@plt>
    c1b4:      	tbnz	w0, #0x1f, 0xc25c <mf_enhanced_auth_static+0x194>
    c1b8:      	mov	w1, #0xb                // =11
    c1bc:      	mov	w2, #0x1                // =1
    c1c0:      	mov	x0, x24
    c1c4:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    c1c8:      	tbnz	w0, #0x1f, 0xc268 <mf_enhanced_auth_static+0x1a0>
    c1cc:      	ldr	x8, [x22, #0x128]
    c1d0:      	ldrb	w9, [sp, #0x1a8]
    c1d4:      	ldrb	w10, [sp, #0x1a9]
    c1d8:      	lsl	x12, x19, #4
    c1dc:      	ldrb	w11, [sp, #0x1aa]
    c1e0:      	sub	x12, x12, x19
    c1e4:      	ldrb	w13, [sp, #0x1ab]
    c1e8:      	stp	x23, x12, [sp, #0x40]
    c1ec:      	add	x8, x8, x12
    c1f0:      	ldrb	w12, [x8, #0xc]
    c1f4:      	bfi	x10, x9, #8, #8
    c1f8:      	bfi	x11, x10, #8, #16
    c1fc:      	bfi	x13, x11, #8, #24
    c200:      	stp	x13, x24, [sp, #0x60]
    c204:      	str	x20, [sp, #0x28]
    c208:      	str	x21, [sp, #0x58]
    c20c:      	stp	w26, w25, [sp, #0x34]
    c210:      	str	w27, [sp, #0x3c]
    c214:      	cbz	w12, 0xc2ac <mf_enhanced_auth_static+0x1e4>
    c218:      	ldrb	w10, [x8]
    c21c:      	ldrb	w11, [x8, #0x1]
    c220:      	ldrb	w12, [x8, #0x2]
    c224:      	ldrb	w13, [x8, #0x3]
    c228:      	ldrb	w9, [x8, #0x4]
    c22c:      	bfi	x11, x10, #8, #8
    c230:      	bfi	x12, x11, #8, #16
    c234:      	bfi	x13, x12, #8, #24
    c238:      	bfi	x9, x13, #8, #56
    c23c:      	add	x8, x8, #0x5
    c240:      	b	0xc2d4 <mf_enhanced_auth_static+0x20c>
    c244:      	adrp	x1, 0x31000 <combrute+0x70>
    c248:      	add	x1, x1, #0xdad
    c24c:      	b	0xc270 <mf_enhanced_auth_static+0x1a8>
    c250:      	adrp	x1, 0x31000 <combrute+0x70>
    c254:      	add	x1, x1, #0xec1
    c258:      	b	0xc270 <mf_enhanced_auth_static+0x1a8>
    c25c:      	adrp	x1, 0x31000 <combrute+0x70>
    c260:      	add	x1, x1, #0xee6
    c264:      	b	0xc270 <mf_enhanced_auth_static+0x1a8>
    c268:      	adrp	x1, 0x31000 <combrute+0x70>
    c26c:      	add	x1, x1, #0xf0e
    c270:      	mov	x0, x24
    c274:      	bl	0x6b50 <nfc_perror@plt>
    c278:      	mov	w0, #-0x1               // =-1
    c27c:      	ldr	x8, [x21, #0x28]
    c280:      	ldur	x9, [x29, #-0x60]
    c284:      	cmp	x8, x9
    c288:      	b.ne	0xd278 <mf_enhanced_auth_static+0x11b0>
    c28c:      	add	sp, sp, #0x2c0
    c290:      	ldp	x29, x30, [sp, #0x50]
    c294:      	ldp	x20, x19, [sp, #0x40]
    c298:      	ldp	x22, x21, [sp, #0x30]
    c29c:      	ldp	x24, x23, [sp, #0x20]
    c2a0:      	ldp	x26, x25, [sp, #0x10]
    c2a4:      	ldp	x28, x27, [sp], #0x60
    c2a8:      	ret
    c2ac:      	ldrb	w10, [x8, #0x6]
    c2b0:      	ldrb	w11, [x8, #0x7]
    c2b4:      	ldrb	w12, [x8, #0x8]
    c2b8:      	ldrb	w13, [x8, #0x9]
    c2bc:      	ldrb	w9, [x8, #0xa]
    c2c0:      	bfi	x11, x10, #8, #8
    c2c4:      	bfi	x12, x11, #8, #16
    c2c8:      	bfi	x13, x12, #8, #24
    c2cc:      	bfi	x9, x13, #8, #56
    c2d0:      	add	x8, x8, #0xb
    c2d4:      	ldrb	w0, [x8]
    c2d8:      	mov	w25, #0xc8b0            // =51376
    c2dc:      	mov	w27, #0xe458            // =58456
    c2e0:      	movk	w25, #0x3, lsl #16
    c2e4:      	bfi	x0, x9, #8, #56
    c2e8:      	movk	w27, #0x1, lsl #16
    c2ec:      	bl	0x6770 <crypto1_create@plt>
    c2f0:      	ldr	w8, [sp, #0x1a8]
    c2f4:      	ldr	w9, [x22, #0x144]
    c2f8:      	mov	w2, wzr
    c2fc:      	mov	x26, x0
    c300:      	rev	w8, w8
    c304:      	eor	w1, w9, w8
    c308:      	str	x22, [sp, #0x50]
    c30c:      	bl	0x69f0 <crypto1_word@plt>
    c310:      	mov	x19, xzr
    c314:      	add	x20, sp, #0x74
    c318:      	add	x21, sp, #0x80
    c31c:      	mov	w23, #0xd938            // =55608
    c320:      	add	x22, sp, #0x78
    c324:      	ldrb	w28, [x20, x19]
    c328:      	mov	x0, x26
    c32c:      	mov	w2, wzr
    c330:      	mov	w1, w28
    c334:      	bl	0x68f0 <crypto1_byte@plt>
    c338:      	eor	w8, w0, w28
    c33c:      	strb	w8, [x21, x19]
    c340:      	ldr	w8, [x26]
    c344:      	mov	w11, #0x22c0            // =8896
    c348:      	movk	w11, #0xf, lsl #16
    c34c:      	mov	w0, w28
    c350:      	and	x9, x8, #0xf
    c354:      	lsr	w9, w11, w9
    c358:      	mov	w11, #0xc9c0            // =51648
    c35c:      	ubfx	w10, w8, #4, #4
    c360:      	movk	w11, #0x6, lsl #16
    c364:      	lsr	w10, w11, w10
    c368:      	and	w9, w9, #0x10
    c36c:      	bfxil	w9, w10, #0, #4
    c370:      	ubfx	w10, w8, #8, #4
    c374:      	lsr	w10, w25, w10
    c378:      	bfxil	w9, w10, #0, #3
    c37c:      	ubfx	w10, w8, #12, #4
    c380:      	ubfx	w8, w8, #16, #4
    c384:      	lsr	w10, w27, w10
    c388:      	bfxil	w9, w10, #0, #2
    c38c:      	lsr	w8, w23, w8
    c390:      	bfxil	w9, w8, #0, #1
    c394:      	mov	w8, #0xe80a             // =59402
    c398:      	movk	w8, #0xec57, lsl #16
    c39c:      	lsr	w24, w8, w9
    c3a0:      	bl	0x6980 <oddparity@plt>
    c3a4:      	and	w8, w24, #0x1
    c3a8:      	eor	w8, w8, w0
    c3ac:      	mov	w24, #0xe80a            // =59402
    c3b0:      	strb	w8, [x22, x19]
    c3b4:      	add	x19, x19, #0x1
    c3b8:      	movk	w24, #0xec57, lsl #16
    c3bc:      	cmp	x19, #0x4
    c3c0:      	b.ne	0xc324 <mf_enhanced_auth_static+0x25c>
    c3c4:      	mov	w1, #0x20               // =32
    c3c8:      	ldr	x0, [sp, #0x60]
    c3cc:      	bl	0x6ae0 <prng_successor@plt>
    c3d0:      	add	x8, sp, #0x78
    c3d4:      	add	x9, sp, #0x80
    c3d8:      	mov	w28, w0
    c3dc:      	mov	x20, xzr
    c3e0:      	orr	x21, x8, #0x4
    c3e4:      	orr	x23, x9, #0x4
    c3e8:      	mov	w19, #0xd938            // =55608
    c3ec:      	mov	w1, #0x8                // =8
    c3f0:      	mov	w0, w28
    c3f4:      	bl	0x6ae0 <prng_successor@plt>
    c3f8:      	mov	w28, w0
    c3fc:      	mov	x0, x26
    c400:      	mov	w1, wzr
    c404:      	mov	w2, wzr
    c408:      	bl	0x68f0 <crypto1_byte@plt>
    c40c:      	eor	w8, w0, w28
    c410:      	strb	w8, [x23, x20]
    c414:      	ldr	w8, [x26]
    c418:      	mov	w11, #0x22c0            // =8896
    c41c:      	movk	w11, #0xf, lsl #16
    c420:      	mov	w0, w28
    c424:      	and	x9, x8, #0xf
    c428:      	lsr	w9, w11, w9
    c42c:      	mov	w11, #0xc9c0            // =51648
    c430:      	ubfx	w10, w8, #4, #4
    c434:      	movk	w11, #0x6, lsl #16
    c438:      	lsr	w10, w11, w10
    c43c:      	and	w9, w9, #0x10
    c440:      	bfxil	w9, w10, #0, #4
    c444:      	ubfx	w10, w8, #8, #4
    c448:      	lsr	w10, w25, w10
    c44c:      	bfxil	w9, w10, #0, #3
    c450:      	ubfx	w10, w8, #12, #4
    c454:      	ubfx	w8, w8, #16, #4
    c458:      	lsr	w10, w27, w10
    c45c:      	bfxil	w9, w10, #0, #2
    c460:      	lsr	w8, w19, w8
    c464:      	bfxil	w9, w8, #0, #1
    c468:      	lsr	w22, w24, w9
    c46c:      	bl	0x6980 <oddparity@plt>
    c470:      	and	w8, w22, #0x1
    c474:      	eor	w8, w8, w0
    c478:      	strb	w8, [x21, x20]
    c47c:      	add	x20, x20, #0x1
    c480:      	cmp	x20, #0x4
    c484:      	b.ne	0xc3ec <mf_enhanced_auth_static+0x324>
    c488:      	ldr	x19, [sp, #0x68]
    c48c:      	mov	w1, #0x4                // =4
    c490:      	mov	w2, wzr
    c494:      	mov	x0, x19
    c498:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    c49c:      	tbnz	w0, #0x1f, 0xc638 <mf_enhanced_auth_static+0x570>
    c4a0:      	add	x1, sp, #0x80
    c4a4:      	add	x3, sp, #0x78
    c4a8:      	add	x4, sp, #0x1a8
    c4ac:      	add	x6, sp, #0xa0
    c4b0:      	mov	w2, #0x40               // =64
    c4b4:      	mov	w5, #0x108              // =264
    c4b8:      	mov	x0, x19
    c4bc:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    c4c0:      	cmp	w0, #0x20
    c4c4:      	b.ne	0xcd90 <mf_enhanced_auth_static+0xcc8>
    c4c8:      	mov	w1, #0x20               // =32
    c4cc:      	mov	w0, w28
    c4d0:      	bl	0x6ae0 <prng_successor@plt>
    c4d4:      	mov	w28, w0
    c4d8:      	mov	x0, x26
    c4dc:      	mov	w1, wzr
    c4e0:      	mov	w2, wzr
    c4e4:      	bl	0x69f0 <crypto1_word@plt>
    c4e8:      	ldrb	w8, [sp, #0x1a8]
    c4ec:      	ldrb	w9, [sp, #0x1a9]
    c4f0:      	ldrb	w10, [sp, #0x1aa]
    c4f4:      	ldrb	w11, [sp, #0x1ab]
    c4f8:      	bfi	x9, x8, #8, #8
    c4fc:      	bfi	x10, x9, #8, #16
    c500:      	bfi	x11, x10, #8, #24
    c504:      	mov	w8, w0
    c508:      	eor	x8, x11, x8
    c50c:      	cmp	x8, w28, uxtw
    c510:      	b.ne	0xc8bc <mf_enhanced_auth_static+0x7f4>
    c514:      	mov	w24, #0xe80a            // =59402
    c518:      	mov	w25, #0x22c0            // =8896
    c51c:      	mov	w27, #0xc9c0            // =51648
    c520:      	mov	w20, #0xc8b0            // =51376
    c524:      	mov	w21, #0xe458            // =58456
    c528:      	mov	x19, xzr
    c52c:      	mov	w23, #0xd938            // =55608
    c530:      	add	x28, sp, #0x88
    c534:      	movk	w24, #0xec57, lsl #16
    c538:      	movk	w25, #0xf, lsl #16
    c53c:      	movk	w27, #0x6, lsl #16
    c540:      	movk	w20, #0x3, lsl #16
    c544:      	movk	w21, #0x1, lsl #16
    c548:      	mov	x0, x26
    c54c:      	mov	w1, wzr
    c550:      	mov	w2, wzr
    c554:      	bl	0x68f0 <crypto1_byte@plt>
    c558:      	add	x8, sp, #0x9c
    c55c:      	ldrb	w8, [x8, x19]
    c560:      	add	x10, sp, #0x98
    c564:      	eor	w9, w8, w0
    c568:      	strb	w9, [x10, x19]
    c56c:      	ldr	w9, [x26]
    c570:      	mov	w0, w8
    c574:      	and	x10, x9, #0xf
    c578:      	ubfx	w11, w9, #4, #4
    c57c:      	lsr	w10, w25, w10
    c580:      	lsr	w11, w27, w11
    c584:      	and	w10, w10, #0x10
    c588:      	bfxil	w10, w11, #0, #4
    c58c:      	ubfx	w11, w9, #8, #4
    c590:      	lsr	w11, w20, w11
    c594:      	bfxil	w10, w11, #0, #3
    c598:      	ubfx	w11, w9, #12, #4
    c59c:      	ubfx	w9, w9, #16, #4
    c5a0:      	lsr	w11, w21, w11
    c5a4:      	bfxil	w10, w11, #0, #2
    c5a8:      	lsr	w9, w23, w9
    c5ac:      	bfxil	w10, w9, #0, #1
    c5b0:      	lsr	w22, w24, w10
    c5b4:      	bl	0x6980 <oddparity@plt>
    c5b8:      	and	w8, w22, #0x1
    c5bc:      	eor	w8, w8, w0
    c5c0:      	strb	w8, [x28, x19]
    c5c4:      	add	x19, x19, #0x1
    c5c8:      	cmp	x19, #0x4
    c5cc:      	b.ne	0xc548 <mf_enhanced_auth_static+0x480>
    c5d0:      	ldr	x0, [sp, #0x68]
    c5d4:      	add	x1, sp, #0x98
    c5d8:      	add	x3, sp, #0x88
    c5dc:      	add	x4, sp, #0x1a8
    c5e0:      	add	x6, sp, #0xa0
    c5e4:      	mov	w2, #0x20               // =32
    c5e8:      	mov	w5, #0x108              // =264
    c5ec:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    c5f0:      	ldr	x20, [sp, #0x50]
    c5f4:      	tbnz	w0, #0x1f, 0xcdbc <mf_enhanced_auth_static+0xcf4>
    c5f8:      	ldr	x8, [x20, #0x128]
    c5fc:      	ldr	x9, [sp, #0x48]
    c600:      	add	x8, x8, x9
    c604:      	ldrb	w9, [x8, #0xc]
    c608:      	cbz	w9, 0xc64c <mf_enhanced_auth_static+0x584>
    c60c:      	ldrb	w10, [x8]
    c610:      	ldrb	w11, [x8, #0x1]
    c614:      	ldrb	w12, [x8, #0x2]
    c618:      	ldrb	w13, [x8, #0x3]
    c61c:      	ldrb	w9, [x8, #0x4]
    c620:      	bfi	x11, x10, #8, #8
    c624:      	bfi	x12, x11, #8, #16
    c628:      	bfi	x13, x12, #8, #24
    c62c:      	bfi	x9, x13, #8, #56
    c630:      	add	x8, x8, #0x5
    c634:      	b	0xc674 <mf_enhanced_auth_static+0x5ac>
    c638:      	adrp	x1, 0x31000 <combrute+0x70>
    c63c:      	add	x1, x1, #0xdce
    c640:      	mov	x0, x19
    c644:      	bl	0x6b50 <nfc_perror@plt>
    c648:      	b	0xcdb0 <mf_enhanced_auth_static+0xce8>
    c64c:      	ldrb	w10, [x8, #0x6]
    c650:      	ldrb	w11, [x8, #0x7]
    c654:      	ldrb	w12, [x8, #0x8]
    c658:      	ldrb	w13, [x8, #0x9]
    c65c:      	ldrb	w9, [x8, #0xa]
    c660:      	bfi	x11, x10, #8, #8
    c664:      	bfi	x12, x11, #8, #16
    c668:      	bfi	x13, x12, #8, #24
    c66c:      	bfi	x9, x13, #8, #56
    c670:      	add	x8, x8, #0xb
    c674:      	ldrb	w0, [x8]
    c678:      	bfi	x0, x9, #8, #56
    c67c:      	bl	0x6770 <crypto1_create@plt>
    c680:      	ldr	w8, [sp, #0x1a8]
    c684:      	ldr	w9, [x20, #0x144]
    c688:      	mov	w2, #0x1                // =1
    c68c:      	mov	x26, x0
    c690:      	rev	w19, w8
    c694:      	eor	w1, w9, w19
    c698:      	bl	0x69f0 <crypto1_word@plt>
    c69c:      	ldr	x9, [sp, #0x60]
    c6a0:      	eor	w8, w0, w19
    c6a4:      	cmp	w8, w9
    c6a8:      	b.ne	0xc8d4 <mf_enhanced_auth_static+0x80c>
    c6ac:      	mov	w22, #0x22c0            // =8896
    c6b0:      	mov	w27, #0xc9c0            // =51648
    c6b4:      	mov	w24, #0xc8b0            // =51376
    c6b8:      	mov	w25, #0xe458            // =58456
    c6bc:      	mov	x19, xzr
    c6c0:      	add	x21, sp, #0x80
    c6c4:      	mov	w23, #0xd938            // =55608
    c6c8:      	add	x20, sp, #0x78
    c6cc:      	movk	w22, #0xf, lsl #16
    c6d0:      	movk	w27, #0x6, lsl #16
    c6d4:      	movk	w24, #0x3, lsl #16
    c6d8:      	movk	w25, #0x1, lsl #16
    c6dc:      	add	x8, sp, #0x74
    c6e0:      	ldrb	w28, [x8, x19]
    c6e4:      	mov	x0, x26
    c6e8:      	mov	w2, wzr
    c6ec:      	mov	w1, w28
    c6f0:      	bl	0x68f0 <crypto1_byte@plt>
    c6f4:      	eor	w8, w0, w28
    c6f8:      	strb	w8, [x21, x19]
    c6fc:      	ldr	w8, [x26]
    c700:      	mov	w0, w28
    c704:      	and	x9, x8, #0xf
    c708:      	ubfx	w10, w8, #4, #4
    c70c:      	lsr	w9, w22, w9
    c710:      	lsr	w10, w27, w10
    c714:      	and	w9, w9, #0x10
    c718:      	bfxil	w9, w10, #0, #4
    c71c:      	ubfx	w10, w8, #8, #4
    c720:      	lsr	w10, w24, w10
    c724:      	bfxil	w9, w10, #0, #3
    c728:      	ubfx	w10, w8, #12, #4
    c72c:      	ubfx	w8, w8, #16, #4
    c730:      	lsr	w10, w25, w10
    c734:      	bfxil	w9, w10, #0, #2
    c738:      	lsr	w8, w23, w8
    c73c:      	bfxil	w9, w8, #0, #1
    c740:      	mov	w8, #0xe80a             // =59402
    c744:      	movk	w8, #0xec57, lsl #16
    c748:      	lsr	w22, w8, w9
    c74c:      	bl	0x6980 <oddparity@plt>
    c750:      	and	w8, w22, #0x1
    c754:      	eor	w8, w8, w0
    c758:      	mov	w22, #0x22c0            // =8896
    c75c:      	strb	w8, [x20, x19]
    c760:      	add	x19, x19, #0x1
    c764:      	movk	w22, #0xf, lsl #16
    c768:      	cmp	x19, #0x4
    c76c:      	b.ne	0xc6dc <mf_enhanced_auth_static+0x614>
    c770:      	mov	w1, #0x20               // =32
    c774:      	ldr	x0, [sp, #0x60]
    c778:      	bl	0x6ae0 <prng_successor@plt>
    c77c:      	add	x8, sp, #0x78
    c780:      	add	x9, sp, #0x80
    c784:      	mov	w28, w0
    c788:      	mov	x20, xzr
    c78c:      	orr	x21, x8, #0x4
    c790:      	orr	x23, x9, #0x4
    c794:      	mov	w19, #0xd938            // =55608
    c798:      	mov	w1, #0x8                // =8
    c79c:      	mov	w0, w28
    c7a0:      	bl	0x6ae0 <prng_successor@plt>
    c7a4:      	mov	w28, w0
    c7a8:      	mov	x0, x26
    c7ac:      	mov	w1, wzr
    c7b0:      	mov	w2, wzr
    c7b4:      	bl	0x68f0 <crypto1_byte@plt>
    c7b8:      	eor	w8, w0, w28
    c7bc:      	strb	w8, [x23, x20]
    c7c0:      	ldr	w8, [x26]
    c7c4:      	mov	w0, w28
    c7c8:      	and	x9, x8, #0xf
    c7cc:      	ubfx	w10, w8, #4, #4
    c7d0:      	lsr	w9, w22, w9
    c7d4:      	lsr	w10, w27, w10
    c7d8:      	and	w9, w9, #0x10
    c7dc:      	bfxil	w9, w10, #0, #4
    c7e0:      	ubfx	w10, w8, #8, #4
    c7e4:      	lsr	w10, w24, w10
    c7e8:      	bfxil	w9, w10, #0, #3
    c7ec:      	ubfx	w10, w8, #12, #4
    c7f0:      	ubfx	w8, w8, #16, #4
    c7f4:      	lsr	w10, w25, w10
    c7f8:      	bfxil	w9, w10, #0, #2
    c7fc:      	lsr	w8, w19, w8
    c800:      	bfxil	w9, w8, #0, #1
    c804:      	mov	w8, #0xe80a             // =59402
    c808:      	movk	w8, #0xec57, lsl #16
    c80c:      	lsr	w22, w8, w9
    c810:      	bl	0x6980 <oddparity@plt>
    c814:      	and	w8, w22, #0x1
    c818:      	eor	w8, w8, w0
    c81c:      	mov	w22, #0x22c0            // =8896
    c820:      	strb	w8, [x21, x20]
    c824:      	add	x20, x20, #0x1
    c828:      	movk	w22, #0xf, lsl #16
    c82c:      	cmp	x20, #0x4
    c830:      	b.ne	0xc798 <mf_enhanced_auth_static+0x6d0>
    c834:      	ldr	x19, [sp, #0x68]
    c838:      	mov	w1, #0x4                // =4
    c83c:      	mov	w2, wzr
    c840:      	mov	x0, x19
    c844:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    c848:      	add	x1, sp, #0x80
    c84c:      	add	x3, sp, #0x78
    c850:      	add	x4, sp, #0x1a8
    c854:      	add	x6, sp, #0xa0
    c858:      	mov	w2, #0x40               // =64
    c85c:      	mov	w5, #0x108              // =264
    c860:      	mov	x0, x19
    c864:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    c868:      	cmp	w0, #0x20
    c86c:      	b.ne	0xcd90 <mf_enhanced_auth_static+0xcc8>
    c870:      	mov	w1, #0x20               // =32
    c874:      	mov	w0, w28
    c878:      	bl	0x6ae0 <prng_successor@plt>
    c87c:      	ldrb	w8, [sp, #0x1a8]
    c880:      	ldrb	w9, [sp, #0x1a9]
    c884:      	ldrb	w10, [sp, #0x1aa]
    c888:      	ldrb	w11, [sp, #0x1ab]
    c88c:      	mov	w20, w0
    c890:      	bfi	x9, x8, #8, #8
    c894:      	bfi	x10, x9, #8, #16
    c898:      	bfi	x11, x10, #8, #24
    c89c:      	cmp	x11, w0, uxtw
    c8a0:      	mov	x0, x26
    c8a4:      	mov	w1, wzr
    c8a8:      	mov	w2, wzr
    c8ac:      	cset	w19, eq
    c8b0:      	bl	0x69f0 <crypto1_word@plt>
    c8b4:      	cmp	w0, w19
    c8b8:      	b.ne	0xc8e0 <mf_enhanced_auth_static+0x818>
    c8bc:      	adrp	x8, 0x38000
    c8c0:      	ldr	x8, [x8, #0xe20]
    c8c4:      	adrp	x0, 0x31000 <combrute+0x70>
    c8c8:      	add	x0, x0, #0xf4f
    c8cc:      	mov	w1, #0x2f               // =47
    c8d0:      	b	0xcda4 <mf_enhanced_auth_static+0xcdc>
    c8d4:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    c8d8:      	add	x0, x0, #0xc4d
    c8dc:      	b	0xcdc4 <mf_enhanced_auth_static+0xcfc>
    c8e0:      	ldr	w8, [sp, #0x3c]
    c8e4:      	and	w22, w8, #0xff
    c8e8:      	cmp	w22, #0x64
    c8ec:      	b.ne	0xcdcc <mf_enhanced_auth_static+0xd04>
    c8f0:      	ldr	x8, [sp, #0x40]
    c8f4:      	mov	w24, #0x22c0            // =8896
    c8f8:      	mov	w25, #0xc9c0            // =51648
    c8fc:      	mov	w27, #0xc8b0            // =51376
    c900:      	ldr	w8, [x8, #0xc]
    c904:      	mov	w21, #0xe458            // =58456
    c908:      	movk	w24, #0xf, lsl #16
    c90c:      	movk	w25, #0x6, lsl #16
    c910:      	movk	w27, #0x3, lsl #16
    c914:      	movk	w21, #0x1, lsl #16
    c918:      	cbz	w8, 0xcdf8 <mf_enhanced_auth_static+0xd30>
    c91c:      	add	x8, sp, #0x78
    c920:      	add	x9, sp, #0x80
    c924:      	orr	x8, x8, #0x4
    c928:      	str	w20, [sp, #0x1c]
    c92c:      	add	x23, sp, #0x9c
    c930:      	add	x20, sp, #0x98
    c934:      	str	x8, [sp, #0x10]
    c938:      	orr	x8, x9, #0x4
    c93c:      	str	w22, [sp, #0x4]
    c940:      	str	xzr, [sp, #0x20]
    c944:      	str	x8, [sp, #0x8]
    c948:      	mov	w22, #0xc8b0            // =51376
    c94c:      	mov	w27, #0xc9c0            // =51648
    c950:      	mov	x19, xzr
    c954:      	mov	w28, #0xd938            // =55608
    c958:      	add	x25, sp, #0x88
    c95c:      	movk	w22, #0x3, lsl #16
    c960:      	movk	w27, #0x6, lsl #16
    c964:      	mov	x0, x26
    c968:      	mov	w1, wzr
    c96c:      	mov	w2, wzr
    c970:      	bl	0x68f0 <crypto1_byte@plt>
    c974:      	ldrb	w8, [x23, x19]
    c978:      	eor	w9, w8, w0
    c97c:      	strb	w9, [x20, x19]
    c980:      	ldr	w9, [x26]
    c984:      	mov	w0, w8
    c988:      	and	x10, x9, #0xf
    c98c:      	ubfx	w11, w9, #4, #4
    c990:      	lsr	w10, w24, w10
    c994:      	lsr	w11, w27, w11
    c998:      	and	w10, w10, #0x10
    c99c:      	bfxil	w10, w11, #0, #4
    c9a0:      	ubfx	w11, w9, #8, #4
    c9a4:      	lsr	w11, w22, w11
    c9a8:      	bfxil	w10, w11, #0, #3
    c9ac:      	ubfx	w11, w9, #12, #4
    c9b0:      	ubfx	w9, w9, #16, #4
    c9b4:      	lsr	w11, w21, w11
    c9b8:      	bfxil	w10, w11, #0, #2
    c9bc:      	lsr	w9, w28, w9
    c9c0:      	bfxil	w10, w9, #0, #1
    c9c4:      	mov	w9, #0xe80a             // =59402
    c9c8:      	movk	w9, #0xec57, lsl #16
    c9cc:      	lsr	w20, w9, w10
    c9d0:      	bl	0x6980 <oddparity@plt>
    c9d4:      	and	w8, w20, #0x1
    c9d8:      	eor	w8, w8, w0
    c9dc:      	strb	w8, [x25, x19]
    c9e0:      	add	x19, x19, #0x1
    c9e4:      	add	x20, sp, #0x98
    c9e8:      	cmp	x19, #0x4
    c9ec:      	b.ne	0xc964 <mf_enhanced_auth_static+0x89c>
    c9f0:      	ldr	x0, [sp, #0x68]
    c9f4:      	add	x1, sp, #0x98
    c9f8:      	add	x3, sp, #0x88
    c9fc:      	add	x4, sp, #0x1a8
    ca00:      	add	x6, sp, #0xa0
    ca04:      	mov	w2, #0x20               // =32
    ca08:      	mov	w5, #0x108              // =264
    ca0c:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    ca10:      	tbnz	w0, #0x1f, 0xcdbc <mf_enhanced_auth_static+0xcf4>
    ca14:      	ldp	x9, x19, [sp, #0x48]
    ca18:      	ldr	x8, [x19, #0x128]
    ca1c:      	add	x8, x8, x9
    ca20:      	ldrb	w9, [x8, #0xc]
    ca24:      	cbz	w9, 0xca54 <mf_enhanced_auth_static+0x98c>
    ca28:      	ldrb	w10, [x8]
    ca2c:      	ldrb	w11, [x8, #0x1]
    ca30:      	ldrb	w12, [x8, #0x2]
    ca34:      	ldrb	w13, [x8, #0x3]
    ca38:      	ldrb	w9, [x8, #0x4]
    ca3c:      	bfi	x11, x10, #8, #8
    ca40:      	bfi	x12, x11, #8, #16
    ca44:      	bfi	x13, x12, #8, #24
    ca48:      	bfi	x9, x13, #8, #56
    ca4c:      	add	x8, x8, #0x5
    ca50:      	b	0xca7c <mf_enhanced_auth_static+0x9b4>
    ca54:      	ldrb	w10, [x8, #0x6]
    ca58:      	ldrb	w11, [x8, #0x7]
    ca5c:      	ldrb	w12, [x8, #0x8]
    ca60:      	ldrb	w13, [x8, #0x9]
    ca64:      	ldrb	w9, [x8, #0xa]
    ca68:      	bfi	x11, x10, #8, #8
    ca6c:      	bfi	x12, x11, #8, #16
    ca70:      	bfi	x13, x12, #8, #24
    ca74:      	bfi	x9, x13, #8, #56
    ca78:      	add	x8, x8, #0xb
    ca7c:      	ldrb	w0, [x8]
    ca80:      	bfi	x0, x9, #8, #56
    ca84:      	bl	0x6770 <crypto1_create@plt>
    ca88:      	ldr	w8, [sp, #0x1a8]
    ca8c:      	ldr	w9, [x19, #0x144]
    ca90:      	mov	w2, #0x1                // =1
    ca94:      	mov	x26, x0
    ca98:      	rev	w19, w8
    ca9c:      	eor	w1, w9, w19
    caa0:      	bl	0x69f0 <crypto1_word@plt>
    caa4:      	eor	w20, w0, w19
    caa8:      	mov	w0, #0x20000            // =131072
    caac:      	bl	0x6bb0 <malloc@plt>
    cab0:      	cbz	x0, 0xcb28 <mf_enhanced_auth_static+0xa60>
    cab4:      	mov	w9, #0x1                // =1
    cab8:      	mov	w8, #0x1                // =1
    cabc:      	and	w10, w8, #0xffff
    cac0:      	ubfx	w11, w8, #8, #8
    cac4:      	bfi	w11, w8, #8, #8
    cac8:      	eor	w13, w10, w10, lsr #2
    cacc:      	and	w12, w9, #0xffff
    cad0:      	strh	w9, [x0, w11, uxtw #1]
    cad4:      	eor	w9, w13, w10, lsr #3
    cad8:      	ubfx	w8, w8, #1, #15
    cadc:      	eor	w10, w9, w10, lsr #5
    cae0:      	add	w9, w12, #0x1
    cae4:      	bfi	w8, w10, #15, #16
    cae8:      	tbz	w9, #0x10, 0xcabc <mf_enhanced_auth_static+0x9f4>
    caec:      	lsr	w8, w20, #16
    caf0:      	ldrh	w8, [x0, w8, uxtw #1]
    caf4:      	and	w9, w20, #0xffff
    caf8:      	ldrh	w9, [x0, w9, uxtw #1]
    cafc:      	eor	w8, w8, #0xffff
    cb00:      	add	w8, w9, w8
    cb04:      	mov	w9, #0x8001             // =32769
    cb08:      	movk	w9, #0x8000, lsl #16
    cb0c:      	umull	x9, w8, w9
    cb10:      	lsr	x9, x9, #47
    cb14:      	sub	w9, w9, w9, lsl #16
    cb18:      	add	w19, w8, w9
    cb1c:      	bl	0x6c60 <free@plt>
    cb20:      	cmp	w19, #0x10
    cb24:      	b.ne	0xd1c0 <mf_enhanced_auth_static+0x10f8>
    cb28:      	ldr	w0, [sp, #0x1c]
    cb2c:      	mov	w1, w20
    cb30:      	str	w20, [sp, #0x3c]
    cb34:      	bl	0x6b10 <nonce_distance@plt>
    cb38:      	ldr	x8, [sp, #0x40]
    cb3c:      	ldr	x9, [sp, #0x20]
    cb40:      	mov	w22, #0xe80a            // =59402
    cb44:      	mov	w21, #0x22c0            // =8896
    cb48:      	ldr	x8, [x8]
    cb4c:      	mov	w27, #0xc9c0            // =51648
    cb50:      	mov	w25, #0xe458            // =58456
    cb54:      	mov	x19, xzr
    cb58:      	movk	w22, #0xec57, lsl #16
    cb5c:      	movk	w21, #0xf, lsl #16
    cb60:      	movk	w27, #0x6, lsl #16
    cb64:      	movk	w25, #0x1, lsl #16
    cb68:      	mov	w23, #0xd938            // =55608
    cb6c:      	add	x24, sp, #0x74
    cb70:      	str	w0, [x8, x9, lsl #2]
    cb74:      	ldrb	w28, [x24, x19]
    cb78:      	mov	x0, x26
    cb7c:      	mov	w2, wzr
    cb80:      	mov	w1, w28
    cb84:      	bl	0x68f0 <crypto1_byte@plt>
    cb88:      	eor	w8, w0, w28
    cb8c:      	add	x9, sp, #0x80
    cb90:      	strb	w8, [x9, x19]
    cb94:      	ldr	w8, [x26]
    cb98:      	mov	w11, #0xc8b0            // =51376
    cb9c:      	movk	w11, #0x3, lsl #16
    cba0:      	mov	w0, w28
    cba4:      	and	x9, x8, #0xf
    cba8:      	ubfx	w10, w8, #4, #4
    cbac:      	lsr	w9, w21, w9
    cbb0:      	lsr	w10, w27, w10
    cbb4:      	and	w9, w9, #0x10
    cbb8:      	bfxil	w9, w10, #0, #4
    cbbc:      	ubfx	w10, w8, #8, #4
    cbc0:      	lsr	w10, w11, w10
    cbc4:      	bfxil	w9, w10, #0, #3
    cbc8:      	ubfx	w10, w8, #12, #4
    cbcc:      	ubfx	w8, w8, #16, #4
    cbd0:      	lsr	w10, w25, w10
    cbd4:      	bfxil	w9, w10, #0, #2
    cbd8:      	lsr	w8, w23, w8
    cbdc:      	bfxil	w9, w8, #0, #1
    cbe0:      	lsr	w20, w22, w9
    cbe4:      	bl	0x6980 <oddparity@plt>
    cbe8:      	and	w8, w20, #0x1
    cbec:      	eor	w8, w8, w0
    cbf0:      	add	x9, sp, #0x78
    cbf4:      	strb	w8, [x9, x19]
    cbf8:      	add	x19, x19, #0x1
    cbfc:      	cmp	x19, #0x4
    cc00:      	b.ne	0xcb74 <mf_enhanced_auth_static+0xaac>
    cc04:      	ldr	w0, [sp, #0x3c]
    cc08:      	mov	w1, #0x20               // =32
    cc0c:      	bl	0x6ae0 <prng_successor@plt>
    cc10:      	ldp	x23, x25, [sp, #0x8]
    cc14:      	mov	w21, #0xe458            // =58456
    cc18:      	mov	w27, #0xc8b0            // =51376
    cc1c:      	mov	w24, #0x22c0            // =8896
    cc20:      	mov	w28, w0
    cc24:      	mov	x19, xzr
    cc28:      	movk	w21, #0x1, lsl #16
    cc2c:      	movk	w27, #0x3, lsl #16
    cc30:      	movk	w24, #0xf, lsl #16
    cc34:      	mov	w1, #0x8                // =8
    cc38:      	mov	w0, w28
    cc3c:      	bl	0x6ae0 <prng_successor@plt>
    cc40:      	mov	w28, w0
    cc44:      	mov	x0, x26
    cc48:      	mov	w1, wzr
    cc4c:      	mov	w2, wzr
    cc50:      	bl	0x68f0 <crypto1_byte@plt>
    cc54:      	eor	w8, w0, w28
    cc58:      	strb	w8, [x23, x19]
    cc5c:      	ldr	w8, [x26]
    cc60:      	mov	w11, #0xc9c0            // =51648
    cc64:      	movk	w11, #0x6, lsl #16
    cc68:      	mov	w0, w28
    cc6c:      	and	x9, x8, #0xf
    cc70:      	ubfx	w10, w8, #4, #4
    cc74:      	lsr	w9, w24, w9
    cc78:      	lsr	w10, w11, w10
    cc7c:      	and	w9, w9, #0x10
    cc80:      	bfxil	w9, w10, #0, #4
    cc84:      	ubfx	w10, w8, #8, #4
    cc88:      	lsr	w10, w27, w10
    cc8c:      	bfxil	w9, w10, #0, #3
    cc90:      	ubfx	w10, w8, #12, #4
    cc94:      	lsr	w10, w21, w10
    cc98:      	ubfx	w8, w8, #16, #4
    cc9c:      	bfxil	w9, w10, #0, #2
    cca0:      	mov	w10, #0xd938            // =55608
    cca4:      	lsr	w8, w10, w8
    cca8:      	bfxil	w9, w8, #0, #1
    ccac:      	lsr	w20, w22, w9
    ccb0:      	bl	0x6980 <oddparity@plt>
    ccb4:      	and	w8, w20, #0x1
    ccb8:      	eor	w8, w8, w0
    ccbc:      	strb	w8, [x25, x19]
    ccc0:      	add	x19, x19, #0x1
    ccc4:      	cmp	x19, #0x4
    ccc8:      	b.ne	0xcc34 <mf_enhanced_auth_static+0xb6c>
    cccc:      	ldr	x19, [sp, #0x68]
    ccd0:      	mov	w1, #0x4                // =4
    ccd4:      	mov	w2, wzr
    ccd8:      	mov	x0, x19
    ccdc:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    cce0:      	add	x1, sp, #0x80
    cce4:      	add	x3, sp, #0x78
    cce8:      	add	x4, sp, #0x1a8
    ccec:      	add	x6, sp, #0xa0
    ccf0:      	mov	w2, #0x40               // =64
    ccf4:      	mov	w5, #0x108              // =264
    ccf8:      	mov	x0, x19
    ccfc:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    cd00:      	cmp	w0, #0x20
    cd04:      	add	x23, sp, #0x9c
    cd08:      	b.ne	0xcd90 <mf_enhanced_auth_static+0xcc8>
    cd0c:      	mov	w1, #0x20               // =32
    cd10:      	mov	w0, w28
    cd14:      	bl	0x6ae0 <prng_successor@plt>
    cd18:      	mov	w19, w0
    cd1c:      	mov	x0, x26
    cd20:      	mov	w1, wzr
    cd24:      	mov	w2, wzr
    cd28:      	bl	0x69f0 <crypto1_word@plt>
    cd2c:      	ldrb	w8, [sp, #0x1a8]
    cd30:      	ldrb	w9, [sp, #0x1a9]
    cd34:      	ldrb	w10, [sp, #0x1aa]
    cd38:      	ldrb	w11, [sp, #0x1ab]
    cd3c:      	bfi	x9, x8, #8, #8
    cd40:      	bfi	x10, x9, #8, #16
    cd44:      	bfi	x11, x10, #8, #24
    cd48:      	mov	w8, w0
    cd4c:      	eor	x8, x11, x8
    cd50:      	cmp	x8, w19, uxtw
    cd54:      	b.ne	0xc8bc <mf_enhanced_auth_static+0x7f4>
    cd58:      	ldr	x8, [sp, #0x40]
    cd5c:      	str	w19, [sp, #0x1c]
    cd60:      	add	x20, sp, #0x98
    cd64:      	ldr	w19, [x8, #0xc]
    cd68:      	ldr	x8, [sp, #0x20]
    cd6c:      	add	x8, x8, #0x1
    cd70:      	cmp	x8, x19
    cd74:      	str	x8, [sp, #0x20]
    cd78:      	b.lo	0xc948 <mf_enhanced_auth_static+0x880>
    cd7c:      	ldr	w21, [sp, #0x3c]
    cd80:      	ldr	w22, [sp, #0x4]
    cd84:      	mov	w25, #0xc9c0            // =51648
    cd88:      	movk	w25, #0x6, lsl #16
    cd8c:      	b	0xce04 <mf_enhanced_auth_static+0xd3c>
    cd90:      	adrp	x8, 0x38000
    cd94:      	ldr	x8, [x8, #0xe20]
    cd98:      	adrp	x0, 0x31000 <combrute+0x70>
    cd9c:      	add	x0, x0, #0xf2b
    cda0:      	mov	w1, #0x23               // =35
    cda4:      	add	x3, x8, #0x130
    cda8:      	mov	w2, #0x1                // =1
    cdac:      	bl	0x6c40 <fwrite@plt>
    cdb0:      	mov	w0, #-0x1               // =-1
    cdb4:      	ldr	x21, [sp, #0x58]
    cdb8:      	b	0xc27c <mf_enhanced_auth_static+0x1b4>
    cdbc:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    cdc0:      	add	x0, x0, #0xd99
    cdc4:      	bl	0x6a10 <puts@plt>
    cdc8:      	b	0xcdb0 <mf_enhanced_auth_static+0xce8>
    cdcc:      	ldr	x8, [sp, #0x60]
    cdd0:      	mov	w24, #0x22c0            // =8896
    cdd4:      	mov	w25, #0xc9c0            // =51648
    cdd8:      	mov	w27, #0xc8b0            // =51376
    cddc:      	mov	w21, w8
    cde0:      	movk	w24, #0xf, lsl #16
    cde4:      	movk	w25, #0x6, lsl #16
    cde8:      	movk	w27, #0x3, lsl #16
    cdec:      	cmp	w22, #0x72
    cdf0:      	b.eq	0xce48 <mf_enhanced_auth_static+0xd80>
    cdf4:      	b	0xd240 <mf_enhanced_auth_static+0x1178>
    cdf8:      	ldr	x8, [sp, #0x60]
    cdfc:      	mov	w19, wzr
    ce00:      	mov	w21, w8
    ce04:      	ldr	x23, [sp, #0x40]
    ce08:      	adrp	x3, 0x38000
    ce0c:      	cmp	w19, #0x0
    ce10:      	mov	w1, w19
    ce14:      	ldr	x28, [x23]
    ce18:      	ldr	x3, [x3, #0xff8]
    ce1c:      	mov	w2, #0x4                // =4
    ce20:      	cinc	w20, w19, lt
    ce24:      	mov	x0, x28
    ce28:      	bl	0x66f0 <qsort@plt>
    ce2c:      	and	w8, w19, #0x1
    ce30:      	add	w8, w8, w20, asr #1
    ce34:      	sub	w8, w8, #0x1
    ce38:      	ldr	w8, [x28, w8, sxtw #2]
    ce3c:      	str	w8, [x23, #0x8]
    ce40:      	cmp	w22, #0x72
    ce44:      	b.ne	0xd240 <mf_enhanced_auth_static+0x1178>
    ce48:      	ldr	w8, [sp, #0x38]
    ce4c:      	add	x0, sp, #0x9c
    ce50:      	mov	w1, #0x2                // =2
    ce54:      	str	w21, [sp, #0x3c]
    ce58:      	tst	w8, #0x1
    ce5c:      	mov	w8, #0x60               // =96
    ce60:      	cinc	w8, w8, eq
    ce64:      	strb	w8, [sp, #0x9c]
    ce68:      	ldr	w8, [sp, #0x34]
    ce6c:      	strb	w8, [sp, #0x9d]
    ce70:      	bl	0x6820 <iso14443a_crc_append@plt>
    ce74:      	mov	w19, #0xe458            // =58456
    ce78:      	mov	w28, #0xe80a            // =59402
    ce7c:      	mov	x20, xzr
    ce80:      	add	x21, sp, #0x98
    ce84:      	movk	w19, #0x1, lsl #16
    ce88:      	mov	w23, #0xd938            // =55608
    ce8c:      	add	x22, sp, #0x88
    ce90:      	movk	w28, #0xec57, lsl #16
    ce94:      	mov	x0, x26
    ce98:      	mov	w1, wzr
    ce9c:      	mov	w2, wzr
    cea0:      	bl	0x68f0 <crypto1_byte@plt>
    cea4:      	add	x8, sp, #0x9c
    cea8:      	ldrb	w8, [x8, x20]
    ceac:      	eor	w9, w8, w0
    ceb0:      	strb	w9, [x21, x20]
    ceb4:      	ldr	w9, [x26]
    ceb8:      	mov	w0, w8
    cebc:      	and	x10, x9, #0xf
    cec0:      	ubfx	w11, w9, #4, #4
    cec4:      	lsr	w10, w24, w10
    cec8:      	lsr	w11, w25, w11
    cecc:      	and	w10, w10, #0x10
    ced0:      	bfxil	w10, w11, #0, #4
    ced4:      	ubfx	w11, w9, #8, #4
    ced8:      	lsr	w11, w27, w11
    cedc:      	bfxil	w10, w11, #0, #3
    cee0:      	ubfx	w11, w9, #12, #4
    cee4:      	ubfx	w9, w9, #16, #4
    cee8:      	lsr	w11, w19, w11
    ceec:      	bfxil	w10, w11, #0, #2
    cef0:      	lsr	w9, w23, w9
    cef4:      	bfxil	w10, w9, #0, #1
    cef8:      	lsr	w24, w28, w10
    cefc:      	bl	0x6980 <oddparity@plt>
    cf00:      	and	w8, w24, #0x1
    cf04:      	eor	w8, w8, w0
    cf08:      	mov	w24, #0x22c0            // =8896
    cf0c:      	strb	w8, [x22, x20]
    cf10:      	add	x20, x20, #0x1
    cf14:      	movk	w24, #0xf, lsl #16
    cf18:      	cmp	x20, #0x4
    cf1c:      	b.ne	0xce94 <mf_enhanced_auth_static+0xdcc>
    cf20:      	ldr	x19, [sp, #0x68]
    cf24:      	add	x1, sp, #0x98
    cf28:      	add	x3, sp, #0x88
    cf2c:      	add	x4, sp, #0x1a8
    cf30:      	add	x6, sp, #0xa0
    cf34:      	mov	w2, #0x20               // =32
    cf38:      	mov	w5, #0x108              // =264
    cf3c:      	mov	x0, x19
    cf40:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    cf44:      	ldr	x21, [sp, #0x58]
    cf48:      	tbnz	w0, #0x1f, 0xd17c <mf_enhanced_auth_static+0x10b4>
    cf4c:      	mov	w1, #0x4                // =4
    cf50:      	mov	w2, #0x1                // =1
    cf54:      	mov	x0, x19
    cf58:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    cf5c:      	tbnz	w0, #0x1f, 0xd1a0 <mf_enhanced_auth_static+0x10d8>
    cf60:      	mov	w1, #0x3                // =3
    cf64:      	mov	w2, #0x1                // =1
    cf68:      	mov	x0, x19
    cf6c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    cf70:      	tbnz	w0, #0x1f, 0xd1b0 <mf_enhanced_auth_static+0x10e8>
    cf74:      	ldrb	w0, [sp, #0x1a8]
    cf78:      	ldrb	w8, [sp, #0x1a9]
    cf7c:      	ldrb	w9, [sp, #0x1aa]
    cf80:      	ldrb	w23, [sp, #0x1ab]
    cf84:      	and	x10, x0, #0xff
    cf88:      	bfi	x8, x10, #8, #8
    cf8c:      	bfi	x9, x8, #8, #16
    cf90:      	and	x19, x23, #0xff
    cf94:      	bfi	x19, x9, #8, #24
    cf98:      	bl	0x6980 <oddparity@plt>
    cf9c:      	ldrb	w8, [sp, #0xa0]
    cfa0:      	ldr	x20, [sp, #0x40]
    cfa4:      	cmp	w8, w0, uxtb
    cfa8:      	cset	w8, ne
    cfac:      	strb	w8, [x20, #0x14]
    cfb0:      	ldrb	w0, [sp, #0x1a9]
    cfb4:      	bl	0x6980 <oddparity@plt>
    cfb8:      	ldrb	w8, [sp, #0xa1]
    cfbc:      	cmp	w8, w0, uxtb
    cfc0:      	cset	w8, ne
    cfc4:      	strb	w8, [x20, #0x15]
    cfc8:      	ldrb	w0, [sp, #0x1aa]
    cfcc:      	bl	0x6980 <oddparity@plt>
    cfd0:      	ldrb	w8, [sp, #0xa2]
    cfd4:      	cmp	w8, w0, uxtb
    cfd8:      	cset	w8, ne
    cfdc:      	strb	w8, [x20, #0x16]
    cfe0:      	ldrb	w0, [sp, #0x1a8]
    cfe4:      	bl	0x6980 <oddparity@plt>
    cfe8:      	ldrb	w0, [sp, #0x1a9]
    cfec:      	bl	0x6980 <oddparity@plt>
    cff0:      	ldrb	w0, [sp, #0x1aa]
    cff4:      	bl	0x6980 <oddparity@plt>
    cff8:      	ldrb	w0, [sp, #0x1ab]
    cffc:      	bl	0x6980 <oddparity@plt>
    d000:      	ldrb	w8, [sp, #0xa3]
    d004:      	cmp	w8, w0, uxtb
    d008:      	ubfx	x0, x19, #24, #8
    d00c:      	cset	w20, ne
    d010:      	bl	0x6980 <oddparity@plt>
    d014:      	ubfx	x0, x19, #16, #16
    d018:      	bl	0x6980 <oddparity@plt>
    d01c:      	ubfx	x0, x19, #8, #24
    d020:      	bl	0x6980 <oddparity@plt>
    d024:      	mov	w0, w23
    d028:      	bl	0x6980 <oddparity@plt>
    d02c:      	mov	w23, w0
    d030:      	mov	x0, xzr
    d034:      	bl	0x6770 <crypto1_create@plt>
    d038:      	cbz	x0, 0xd1d8 <mf_enhanced_auth_static+0x1110>
    d03c:      	adrp	x8, 0x38000
    d040:      	eor	w27, w23, w20
    d044:      	ldr	x20, [sp, #0x60]
    d048:      	ldr	x8, [x8, #0xe20]
    d04c:      	mov	x22, x0
    d050:      	eor	w23, w19, w20
    d054:      	add	x0, x8, #0x98
    d058:      	bl	0x6830 <fflush@plt>
    d05c:      	ldr	x21, [sp, #0x50]
    d060:      	mov	w0, w23
    d064:      	ldr	w8, [x21, #0x144]
    d068:      	eor	w1, w8, w20
    d06c:      	bl	0x6850 <lfsr_recovery32@plt>
    d070:      	ldr	x20, [sp, #0x28]
    d074:      	mov	w19, #0x8db9            // =36281
    d078:      	mov	x25, x0
    d07c:      	mov	w23, wzr
    d080:      	movk	w19, #0x6, lsl #16
    d084:      	str	x0, [sp, #0x68]
    d088:      	ldr	w8, [x25]
    d08c:      	cbnz	w8, 0xd0ac <mf_enhanced_auth_static+0xfe4>
    d090:      	ldr	w8, [x25, #0x4]
    d094:      	cbnz	w8, 0xd0ac <mf_enhanced_auth_static+0xfe4>
    d098:      	b	0xd204 <mf_enhanced_auth_static+0x113c>
    d09c:      	ldr	x21, [sp, #0x50]
    d0a0:      	add	x25, x25, #0x8
    d0a4:      	ldr	w8, [x25]
    d0a8:      	cbz	w8, 0xd090 <mf_enhanced_auth_static+0xfc8>
    d0ac:      	ldr	w8, [x21, #0x144]
    d0b0:      	ldr	x9, [sp, #0x60]
    d0b4:      	mov	x0, x25
    d0b8:      	mov	w2, wzr
    d0bc:      	eor	w1, w8, w9
    d0c0:      	bl	0x6c20 <lfsr_rollback_word@plt>
    d0c4:      	add	x1, sp, #0x90
    d0c8:      	mov	x0, x25
    d0cc:      	bl	0x65a0 <crypto1_get_lfsr@plt>
    d0d0:      	ldr	x1, [sp, #0x90]
    d0d4:      	mov	x0, x22
    d0d8:      	bl	0x6c50 <crypto1_init@plt>
    d0dc:      	ldr	w8, [x21, #0x144]
    d0e0:      	ldr	w21, [sp, #0x3c]
    d0e4:      	mov	x0, x22
    d0e8:      	mov	w2, wzr
    d0ec:      	eor	w1, w8, w21
    d0f0:      	bl	0x69f0 <crypto1_word@plt>
    d0f4:      	mov	x0, x22
    d0f8:      	mov	w1, wzr
    d0fc:      	mov	w2, wzr
    d100:      	bl	0x69f0 <crypto1_word@plt>
    d104:      	mov	w28, w0
    d108:      	mov	w0, w21
    d10c:      	bl	0x6980 <oddparity@plt>
    d110:      	mov	w9, #0x7e91             // =32401
    d114:      	ldr	w8, [x20, #0x8]
    d118:      	movk	w9, #0x3afb, lsl #16
    d11c:      	mul	w9, w23, w9
    d120:      	ror	w9, w9, #0x4
    d124:      	cmp	w9, w19
    d128:      	mov	w24, w0
    d12c:      	b.lo	0xd138 <mf_enhanced_auth_static+0x1070>
    d130:      	cmp	w23, w8
    d134:      	b.lo	0xd158 <mf_enhanced_auth_static+0x1090>
    d138:      	ldr	x0, [x20]
    d13c:      	mov	w9, #0x2710             // =10000
    d140:      	add	w8, w8, w9
    d144:      	lsl	x1, x8, #3
    d148:      	str	w8, [x20, #0x8]
    d14c:      	bl	0x6580 <realloc@plt>
    d150:      	str	x0, [x20]
    d154:      	cbz	x0, 0xd260 <mf_enhanced_auth_static+0x1198>
    d158:      	eor	w8, w27, w28, lsr #24
    d15c:      	and	w8, w8, #0x1
    d160:      	cmp	w8, w24, uxtb
    d164:      	b.ne	0xd09c <mf_enhanced_auth_static+0xfd4>
    d168:      	ldr	x8, [sp, #0x90]
    d16c:      	ldr	x9, [x20]
    d170:      	str	x8, [x9, w23, uxtw #3]
    d174:      	add	w23, w23, #0x1
    d178:      	b	0xd09c <mf_enhanced_auth_static+0xfd4>
    d17c:      	adrp	x8, 0x38000
    d180:      	ldr	x8, [x8, #0xe20]
    d184:      	adrp	x0, 0x31000 <combrute+0x70>
    d188:      	add	x0, x0, #0xf7f
    d18c:      	mov	w1, #0x2b               // =43
    d190:      	add	x3, x8, #0x130
    d194:      	mov	w2, #0x1                // =1
    d198:      	bl	0x6c40 <fwrite@plt>
    d19c:      	b	0xc278 <mf_enhanced_auth_static+0x1b0>
    d1a0:      	adrp	x1, 0x31000 <combrute+0x70>
    d1a4:      	add	x1, x1, #0xfab
    d1a8:      	mov	x0, x19
    d1ac:      	b	0xc274 <mf_enhanced_auth_static+0x1ac>
    d1b0:      	adrp	x1, 0x31000 <combrute+0x70>
    d1b4:      	add	x1, x1, #0xfd9
    d1b8:      	mov	x0, x19
    d1bc:      	b	0xc274 <mf_enhanced_auth_static+0x1ac>
    d1c0:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    d1c4:      	add	x0, x0, #0xd71
    d1c8:      	bl	0x6a10 <puts@plt>
    d1cc:      	mov	w0, #0x7961             // =31073
    d1d0:      	movk	w0, #0xfffe, lsl #16
    d1d4:      	b	0xcdb4 <mf_enhanced_auth_static+0xcec>
    d1d8:      	adrp	x8, 0x38000
    d1dc:      	ldr	x8, [x8, #0xe20]
    d1e0:      	adrp	x0, 0x32000 <OddByteParity+0x678>
    d1e4:      	add	x0, x0, #0x2bb
    d1e8:      	mov	w1, #0x20               // =32
    d1ec:      	add	x3, x8, #0x130
    d1f0:      	mov	w2, #0x1                // =1
    d1f4:      	bl	0x6c40 <fwrite@plt>
    d1f8:      	bl	0x68a0 <crypto1_destroy@plt>
    d1fc:      	mov	w0, wzr
    d200:      	b	0xc27c <mf_enhanced_auth_static+0x1b4>
    d204:      	ldr	x0, [sp, #0x68]
    d208:      	bl	0x6c60 <free@plt>
    d20c:      	adrp	x0, 0x32000 <OddByteParity+0x678>
    d210:      	add	x0, x0, #0x310
    d214:      	mov	w1, w23
    d218:      	bl	0x6590 <printf@plt>
    d21c:      	cbz	w23, 0xd240 <mf_enhanced_auth_static+0x1178>
    d220:      	ldr	x19, [sp, #0x28]
    d224:      	mov	w8, w23
    d228:      	lsl	x1, x8, #3
    d22c:      	ldr	x0, [x19]
    d230:      	str	w23, [x19, #0x8]
    d234:      	bl	0x6580 <realloc@plt>
    d238:      	str	x0, [x19]
    d23c:      	cbz	x0, 0xd260 <mf_enhanced_auth_static+0x1198>
    d240:      	mov	x0, x26
    d244:      	bl	0x68a0 <crypto1_destroy@plt>
    d248:      	adrp	x8, 0x38000
    d24c:      	ldr	x8, [x8, #0xe20]
    d250:      	add	x0, x8, #0x98
    d254:      	bl	0x6830 <fflush@plt>
    d258:      	mov	w0, wzr
    d25c:      	b	0xcdb4 <mf_enhanced_auth_static+0xcec>
    d260:      	adrp	x8, 0x38000
    d264:      	ldr	x8, [x8, #0xe20]
    d268:      	adrp	x0, 0x32000 <OddByteParity+0x678>
    d26c:      	add	x0, x0, #0x2dc
    d270:      	mov	w1, #0x33               // =51
    d274:      	b	0xcda4 <mf_enhanced_auth_static+0xcdc>
    d278:      	bl	0x6860 <__stack_chk_fail@plt>
