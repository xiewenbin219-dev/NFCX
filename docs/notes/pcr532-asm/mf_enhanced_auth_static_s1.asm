
apk_x/lib/arm64-v8a/libmfoc.so:	file format elf64-littleaarch64

Disassembly of section .text:

000000000000d2d0 <mf_enhanced_auth_static_s1>:
    d2d0:      	stp	x28, x27, [sp, #-0x60]!
    d2d4:      	stp	x26, x25, [sp, #0x10]
    d2d8:      	stp	x24, x23, [sp, #0x20]
    d2dc:      	stp	x22, x21, [sp, #0x30]
    d2e0:      	stp	x20, x19, [sp, #0x40]
    d2e4:      	stp	x29, x30, [sp, #0x50]
    d2e8:      	add	x29, sp, #0x50
    d2ec:      	sub	sp, sp, #0x2c0
    d2f0:      	mrs	x20, TPIDR_EL0
    d2f4:      	ldr	x8, [x20, #0x28]
    d2f8:      	sxtw	x19, w0
    d2fc:      	sbfiz	x9, x0, #4, #32
    d300:      	sub	x9, x9, x19
    d304:      	stur	x8, [x29, #-0x60]
    d308:      	str	wzr, [sp, #0x74]
    d30c:      	strb	wzr, [sp, #0x9c]
    d310:      	ldr	x8, [x2, #0x128]
    d314:      	mov	w26, w1
    d318:      	add	x0, sp, #0x9c
    d31c:      	mov	w1, #0x2                // =2
    d320:      	add	x8, x8, x9
    d324:      	ldrb	w9, [x8, #0xe]
    d328:      	strh	wzr, [sp, #0x9e]
    d32c:      	strb	wzr, [sp, #0x98]
    d330:      	mov	w25, w7
    d334:      	strb	w9, [sp, #0x9d]
    d338:      	ldrb	w9, [x8, #0xe]
    d33c:      	strh	wzr, [sp, #0x9a]
    d340:      	stp	xzr, xzr, [sp, #0x80]
    d344:      	str	xzr, [sp, #0x78]
    d348:      	strb	w9, [sp, #0x99]
    d34c:      	ldrb	w8, [x8, #0xc]
    d350:      	mov	w27, w6
    d354:      	mov	x21, x5
    d358:      	mov	x23, x4
    d35c:      	cmp	w8, #0x0
    d360:      	mov	w8, #0x60               // =96
    d364:      	cinc	w8, w8, eq
    d368:      	mov	x24, x3
    d36c:      	mov	x22, x2
    d370:      	strb	w8, [sp, #0x9c]
    d374:      	bl	0x6820 <iso14443a_crc_append@plt>
    d378:      	mov	w1, #0x3                // =3
    d37c:      	mov	x0, x24
    d380:      	mov	w2, wzr
    d384:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    d388:      	tbnz	w0, #0x1f, 0xd43c <mf_enhanced_auth_static_s1+0x16c>
    d38c:      	mov	w1, #0xb                // =11
    d390:      	mov	x0, x24
    d394:      	mov	w2, wzr
    d398:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    d39c:      	tbnz	w0, #0x1f, 0xd448 <mf_enhanced_auth_static_s1+0x178>
    d3a0:      	add	x1, sp, #0x9c
    d3a4:      	add	x3, sp, #0x1a8
    d3a8:      	mov	w2, #0x4                // =4
    d3ac:      	mov	w4, #0x108              // =264
    d3b0:      	mov	x0, x24
    d3b4:      	mov	w5, wzr
    d3b8:      	bl	0x6be0 <nfc_initiator_transceive_bytes@plt>
    d3bc:      	tbnz	w0, #0x1f, 0xd454 <mf_enhanced_auth_static_s1+0x184>
    d3c0:      	mov	w1, #0xb                // =11
    d3c4:      	mov	w2, #0x1                // =1
    d3c8:      	mov	x0, x24
    d3cc:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    d3d0:      	tbnz	w0, #0x1f, 0xd460 <mf_enhanced_auth_static_s1+0x190>
    d3d4:      	ldr	x8, [x22, #0x128]
    d3d8:      	lsl	x10, x19, #4
    d3dc:      	sub	x10, x10, x19
    d3e0:      	ldr	w9, [sp, #0x1a8]
    d3e4:      	add	x8, x8, x10
    d3e8:      	str	x10, [sp, #0x40]
    d3ec:      	ldrb	w10, [x8, #0xc]
    d3f0:      	rev	w9, w9
    d3f4:      	str	w9, [sp, #0x58]
    d3f8:      	str	x21, [sp, #0x28]
    d3fc:      	str	x23, [sp, #0x60]
    d400:      	str	x20, [sp, #0x50]
    d404:      	stp	w26, w25, [sp, #0x34]
    d408:      	str	w27, [sp, #0x3c]
    d40c:      	cbz	w10, 0xd4a4 <mf_enhanced_auth_static_s1+0x1d4>
    d410:      	ldrb	w10, [x8]
    d414:      	ldrb	w11, [x8, #0x1]
    d418:      	ldrb	w12, [x8, #0x2]
    d41c:      	ldrb	w13, [x8, #0x3]
    d420:      	ldrb	w9, [x8, #0x4]
    d424:      	bfi	x11, x10, #8, #8
    d428:      	bfi	x12, x11, #8, #16
    d42c:      	bfi	x13, x12, #8, #24
    d430:      	bfi	x9, x13, #8, #56
    d434:      	add	x8, x8, #0x5
    d438:      	b	0xd4cc <mf_enhanced_auth_static_s1+0x1fc>
    d43c:      	adrp	x1, 0x31000 <combrute+0x70>
    d440:      	add	x1, x1, #0xdad
    d444:      	b	0xd468 <mf_enhanced_auth_static_s1+0x198>
    d448:      	adrp	x1, 0x31000 <combrute+0x70>
    d44c:      	add	x1, x1, #0xec1
    d450:      	b	0xd468 <mf_enhanced_auth_static_s1+0x198>
    d454:      	adrp	x1, 0x31000 <combrute+0x70>
    d458:      	add	x1, x1, #0xee6
    d45c:      	b	0xd468 <mf_enhanced_auth_static_s1+0x198>
    d460:      	adrp	x1, 0x31000 <combrute+0x70>
    d464:      	add	x1, x1, #0xf0e
    d468:      	mov	x0, x24
    d46c:      	bl	0x6b50 <nfc_perror@plt>
    d470:      	mov	w0, #-0x1               // =-1
    d474:      	ldr	x8, [x20, #0x28]
    d478:      	ldur	x9, [x29, #-0x60]
    d47c:      	cmp	x8, x9
    d480:      	b.ne	0xdfb4 <mf_enhanced_auth_static_s1+0xce4>
    d484:      	add	sp, sp, #0x2c0
    d488:      	ldp	x29, x30, [sp, #0x50]
    d48c:      	ldp	x20, x19, [sp, #0x40]
    d490:      	ldp	x22, x21, [sp, #0x30]
    d494:      	ldp	x24, x23, [sp, #0x20]
    d498:      	ldp	x26, x25, [sp, #0x10]
    d49c:      	ldp	x28, x27, [sp], #0x60
    d4a0:      	ret
    d4a4:      	ldrb	w10, [x8, #0x6]
    d4a8:      	ldrb	w11, [x8, #0x7]
    d4ac:      	ldrb	w12, [x8, #0x8]
    d4b0:      	ldrb	w13, [x8, #0x9]
    d4b4:      	ldrb	w9, [x8, #0xa]
    d4b8:      	bfi	x11, x10, #8, #8
    d4bc:      	bfi	x12, x11, #8, #16
    d4c0:      	bfi	x13, x12, #8, #24
    d4c4:      	bfi	x9, x13, #8, #56
    d4c8:      	add	x8, x8, #0xb
    d4cc:      	ldrb	w0, [x8]
    d4d0:      	ldrb	w10, [x29, #0x10]
    d4d4:      	mov	w19, #0xc8b0            // =51376
    d4d8:      	mov	w20, #0xe458            // =58456
    d4dc:      	bfi	x0, x9, #8, #56
    d4e0:      	str	x24, [sp, #0x68]
    d4e4:      	str	w10, [sp, #0x24]
    d4e8:      	movk	w19, #0x3, lsl #16
    d4ec:      	movk	w20, #0x1, lsl #16
    d4f0:      	bl	0x6770 <crypto1_create@plt>
    d4f4:      	ldr	w8, [sp, #0x1a8]
    d4f8:      	ldr	w9, [x22, #0x144]
    d4fc:      	mov	w2, wzr
    d500:      	mov	x23, x0
    d504:      	rev	w8, w8
    d508:      	eor	w1, w9, w8
    d50c:      	str	x22, [sp, #0x48]
    d510:      	bl	0x69f0 <crypto1_word@plt>
    d514:      	mov	x21, xzr
    d518:      	add	x22, sp, #0x74
    d51c:      	add	x27, sp, #0x80
    d520:      	mov	w26, #0xd938            // =55608
    d524:      	add	x24, sp, #0x78
    d528:      	ldrb	w28, [x22, x21]
    d52c:      	mov	x0, x23
    d530:      	mov	w2, wzr
    d534:      	mov	w1, w28
    d538:      	bl	0x68f0 <crypto1_byte@plt>
    d53c:      	eor	w8, w0, w28
    d540:      	strb	w8, [x27, x21]
    d544:      	ldr	w8, [x23]
    d548:      	mov	w11, #0x22c0            // =8896
    d54c:      	movk	w11, #0xf, lsl #16
    d550:      	mov	w0, w28
    d554:      	and	x9, x8, #0xf
    d558:      	lsr	w9, w11, w9
    d55c:      	mov	w11, #0xc9c0            // =51648
    d560:      	ubfx	w10, w8, #4, #4
    d564:      	movk	w11, #0x6, lsl #16
    d568:      	lsr	w10, w11, w10
    d56c:      	and	w9, w9, #0x10
    d570:      	bfxil	w9, w10, #0, #4
    d574:      	ubfx	w10, w8, #8, #4
    d578:      	lsr	w10, w19, w10
    d57c:      	bfxil	w9, w10, #0, #3
    d580:      	ubfx	w10, w8, #12, #4
    d584:      	ubfx	w8, w8, #16, #4
    d588:      	lsr	w10, w20, w10
    d58c:      	bfxil	w9, w10, #0, #2
    d590:      	lsr	w8, w26, w8
    d594:      	bfxil	w9, w8, #0, #1
    d598:      	mov	w8, #0xe80a             // =59402
    d59c:      	movk	w8, #0xec57, lsl #16
    d5a0:      	lsr	w25, w8, w9
    d5a4:      	bl	0x6980 <oddparity@plt>
    d5a8:      	and	w8, w25, #0x1
    d5ac:      	eor	w8, w8, w0
    d5b0:      	mov	w25, #0xe80a            // =59402
    d5b4:      	strb	w8, [x24, x21]
    d5b8:      	add	x21, x21, #0x1
    d5bc:      	movk	w25, #0xec57, lsl #16
    d5c0:      	cmp	x21, #0x4
    d5c4:      	b.ne	0xd528 <mf_enhanced_auth_static_s1+0x258>
    d5c8:      	ldr	w0, [sp, #0x58]
    d5cc:      	mov	w1, #0x20               // =32
    d5d0:      	bl	0x6ae0 <prng_successor@plt>
    d5d4:      	add	x8, sp, #0x78
    d5d8:      	add	x9, sp, #0x80
    d5dc:      	mov	w26, w0
    d5e0:      	mov	x28, xzr
    d5e4:      	orr	x27, x8, #0x4
    d5e8:      	orr	x22, x9, #0x4
    d5ec:      	mov	w21, #0xd938            // =55608
    d5f0:      	mov	w1, #0x8                // =8
    d5f4:      	mov	w0, w26
    d5f8:      	bl	0x6ae0 <prng_successor@plt>
    d5fc:      	mov	w26, w0
    d600:      	mov	x0, x23
    d604:      	mov	w1, wzr
    d608:      	mov	w2, wzr
    d60c:      	bl	0x68f0 <crypto1_byte@plt>
    d610:      	eor	w8, w0, w26
    d614:      	strb	w8, [x22, x28]
    d618:      	ldr	w8, [x23]
    d61c:      	mov	w11, #0x22c0            // =8896
    d620:      	movk	w11, #0xf, lsl #16
    d624:      	mov	w0, w26
    d628:      	and	x9, x8, #0xf
    d62c:      	lsr	w9, w11, w9
    d630:      	mov	w11, #0xc9c0            // =51648
    d634:      	ubfx	w10, w8, #4, #4
    d638:      	movk	w11, #0x6, lsl #16
    d63c:      	lsr	w10, w11, w10
    d640:      	and	w9, w9, #0x10
    d644:      	bfxil	w9, w10, #0, #4
    d648:      	ubfx	w10, w8, #8, #4
    d64c:      	lsr	w10, w19, w10
    d650:      	bfxil	w9, w10, #0, #3
    d654:      	ubfx	w10, w8, #12, #4
    d658:      	ubfx	w8, w8, #16, #4
    d65c:      	lsr	w10, w20, w10
    d660:      	bfxil	w9, w10, #0, #2
    d664:      	lsr	w8, w21, w8
    d668:      	bfxil	w9, w8, #0, #1
    d66c:      	lsr	w24, w25, w9
    d670:      	bl	0x6980 <oddparity@plt>
    d674:      	and	w8, w24, #0x1
    d678:      	eor	w8, w8, w0
    d67c:      	strb	w8, [x27, x28]
    d680:      	add	x28, x28, #0x1
    d684:      	cmp	x28, #0x4
    d688:      	b.ne	0xd5f0 <mf_enhanced_auth_static_s1+0x320>
    d68c:      	ldr	x21, [sp, #0x68]
    d690:      	mov	w1, #0x4                // =4
    d694:      	mov	w2, wzr
    d698:      	mov	x0, x21
    d69c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    d6a0:      	ldr	x27, [sp, #0x60]
    d6a4:      	tbnz	w0, #0x1f, 0xdbc0 <mf_enhanced_auth_static_s1+0x8f0>
    d6a8:      	add	x1, sp, #0x80
    d6ac:      	add	x3, sp, #0x78
    d6b0:      	add	x4, sp, #0x1a8
    d6b4:      	add	x6, sp, #0xa0
    d6b8:      	mov	w2, #0x40               // =64
    d6bc:      	mov	w5, #0x108              // =264
    d6c0:      	mov	x0, x21
    d6c4:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    d6c8:      	cmp	w0, #0x20
    d6cc:      	b.ne	0xdbd4 <mf_enhanced_auth_static_s1+0x904>
    d6d0:      	mov	w1, #0x20               // =32
    d6d4:      	mov	w0, w26
    d6d8:      	bl	0x6ae0 <prng_successor@plt>
    d6dc:      	mov	w24, w0
    d6e0:      	mov	x0, x23
    d6e4:      	mov	w1, wzr
    d6e8:      	mov	w2, wzr
    d6ec:      	bl	0x69f0 <crypto1_word@plt>
    d6f0:      	ldrb	w8, [sp, #0x1a8]
    d6f4:      	ldrb	w9, [sp, #0x1a9]
    d6f8:      	ldrb	w10, [sp, #0x1aa]
    d6fc:      	ldrb	w11, [sp, #0x1ab]
    d700:      	bfi	x9, x8, #8, #8
    d704:      	bfi	x10, x9, #8, #16
    d708:      	bfi	x11, x10, #8, #24
    d70c:      	mov	w8, w0
    d710:      	eor	x8, x11, x8
    d714:      	cmp	x8, w24, uxtw
    d718:      	b.ne	0xdbec <mf_enhanced_auth_static_s1+0x91c>
    d71c:      	ldr	w8, [sp, #0x3c]
    d720:      	and	w28, w8, #0xff
    d724:      	cmp	w28, #0x64
    d728:      	b.ne	0xdc58 <mf_enhanced_auth_static_s1+0x988>
    d72c:      	ldr	w8, [x27, #0xc]
    d730:      	mov	w19, #0x22c0            // =8896
    d734:      	mov	w20, #0xc9c0            // =51648
    d738:      	mov	w25, #0xc8b0            // =51376
    d73c:      	mov	w26, #0xe458            // =58456
    d740:      	movk	w19, #0xf, lsl #16
    d744:      	movk	w20, #0x6, lsl #16
    d748:      	movk	w25, #0x3, lsl #16
    d74c:      	movk	w26, #0x1, lsl #16
    d750:      	cbz	w8, 0xdc18 <mf_enhanced_auth_static_s1+0x948>
    d754:      	add	x8, sp, #0x78
    d758:      	add	x9, sp, #0x80
    d75c:      	orr	x8, x8, #0x4
    d760:      	str	w28, [sp, #0xc]
    d764:      	add	x28, sp, #0x9c
    d768:      	add	x22, sp, #0x98
    d76c:      	str	x8, [sp, #0x18]
    d770:      	orr	x8, x9, #0x4
    d774:      	str	xzr, [sp, #0x58]
    d778:      	str	x8, [sp, #0x10]
    d77c:      	str	w24, [sp, #0x3c]
    d780:      	mov	x21, xzr
    d784:      	mov	w27, #0xd938            // =55608
    d788:      	add	x24, sp, #0x88
    d78c:      	mov	x0, x23
    d790:      	mov	w1, wzr
    d794:      	mov	w2, wzr
    d798:      	bl	0x68f0 <crypto1_byte@plt>
    d79c:      	ldrb	w8, [x28, x21]
    d7a0:      	eor	w9, w8, w0
    d7a4:      	strb	w9, [x22, x21]
    d7a8:      	ldr	w9, [x23]
    d7ac:      	mov	w0, w8
    d7b0:      	and	x10, x9, #0xf
    d7b4:      	ubfx	w11, w9, #4, #4
    d7b8:      	lsr	w10, w19, w10
    d7bc:      	lsr	w11, w20, w11
    d7c0:      	and	w10, w10, #0x10
    d7c4:      	bfxil	w10, w11, #0, #4
    d7c8:      	ubfx	w11, w9, #8, #4
    d7cc:      	lsr	w11, w25, w11
    d7d0:      	bfxil	w10, w11, #0, #3
    d7d4:      	ubfx	w11, w9, #12, #4
    d7d8:      	ubfx	w9, w9, #16, #4
    d7dc:      	lsr	w11, w26, w11
    d7e0:      	bfxil	w10, w11, #0, #2
    d7e4:      	lsr	w9, w27, w9
    d7e8:      	bfxil	w10, w9, #0, #1
    d7ec:      	mov	w9, #0xe80a             // =59402
    d7f0:      	movk	w9, #0xec57, lsl #16
    d7f4:      	lsr	w22, w9, w10
    d7f8:      	bl	0x6980 <oddparity@plt>
    d7fc:      	and	w8, w22, #0x1
    d800:      	eor	w8, w8, w0
    d804:      	strb	w8, [x24, x21]
    d808:      	add	x21, x21, #0x1
    d80c:      	add	x22, sp, #0x98
    d810:      	cmp	x21, #0x4
    d814:      	b.ne	0xd78c <mf_enhanced_auth_static_s1+0x4bc>
    d818:      	ldr	x0, [sp, #0x68]
    d81c:      	add	x1, sp, #0x98
    d820:      	add	x3, sp, #0x88
    d824:      	add	x4, sp, #0x1a8
    d828:      	add	x6, sp, #0xa0
    d82c:      	mov	w2, #0x20               // =32
    d830:      	mov	w5, #0x108              // =264
    d834:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    d838:      	tbnz	w0, #0x1f, 0xdf14 <mf_enhanced_auth_static_s1+0xc44>
    d83c:      	ldp	x9, x20, [sp, #0x40]
    d840:      	ldr	x8, [x20, #0x128]
    d844:      	add	x8, x8, x9
    d848:      	ldrb	w9, [x8, #0xc]
    d84c:      	cbz	w9, 0xd87c <mf_enhanced_auth_static_s1+0x5ac>
    d850:      	ldrb	w10, [x8]
    d854:      	ldrb	w11, [x8, #0x1]
    d858:      	ldrb	w12, [x8, #0x2]
    d85c:      	ldrb	w13, [x8, #0x3]
    d860:      	ldrb	w9, [x8, #0x4]
    d864:      	bfi	x11, x10, #8, #8
    d868:      	bfi	x12, x11, #8, #16
    d86c:      	bfi	x13, x12, #8, #24
    d870:      	bfi	x9, x13, #8, #56
    d874:      	add	x8, x8, #0x5
    d878:      	b	0xd8a4 <mf_enhanced_auth_static_s1+0x5d4>
    d87c:      	ldrb	w10, [x8, #0x6]
    d880:      	ldrb	w11, [x8, #0x7]
    d884:      	ldrb	w12, [x8, #0x8]
    d888:      	ldrb	w13, [x8, #0x9]
    d88c:      	ldrb	w9, [x8, #0xa]
    d890:      	bfi	x11, x10, #8, #8
    d894:      	bfi	x12, x11, #8, #16
    d898:      	bfi	x13, x12, #8, #24
    d89c:      	bfi	x9, x13, #8, #56
    d8a0:      	add	x8, x8, #0xb
    d8a4:      	ldrb	w0, [x8]
    d8a8:      	ldr	w19, [sp, #0x3c]
    d8ac:      	ldr	x22, [sp, #0x60]
    d8b0:      	bfi	x0, x9, #8, #56
    d8b4:      	bl	0x6770 <crypto1_create@plt>
    d8b8:      	ldr	w8, [sp, #0x1a8]
    d8bc:      	ldr	w9, [x20, #0x144]
    d8c0:      	mov	w2, #0x1                // =1
    d8c4:      	mov	x23, x0
    d8c8:      	rev	w21, w8
    d8cc:      	eor	w1, w9, w21
    d8d0:      	bl	0x69f0 <crypto1_word@plt>
    d8d4:      	eor	w20, w0, w21
    d8d8:      	mov	w0, #0x20000            // =131072
    d8dc:      	bl	0x6bb0 <malloc@plt>
    d8e0:      	cbz	x0, 0xd958 <mf_enhanced_auth_static_s1+0x688>
    d8e4:      	mov	w9, #0x1                // =1
    d8e8:      	mov	w8, #0x1                // =1
    d8ec:      	and	w10, w8, #0xffff
    d8f0:      	ubfx	w11, w8, #8, #8
    d8f4:      	bfi	w11, w8, #8, #8
    d8f8:      	eor	w13, w10, w10, lsr #2
    d8fc:      	and	w12, w9, #0xffff
    d900:      	strh	w9, [x0, w11, uxtw #1]
    d904:      	eor	w9, w13, w10, lsr #3
    d908:      	ubfx	w8, w8, #1, #15
    d90c:      	eor	w10, w9, w10, lsr #5
    d910:      	add	w9, w12, #0x1
    d914:      	bfi	w8, w10, #15, #16
    d918:      	tbz	w9, #0x10, 0xd8ec <mf_enhanced_auth_static_s1+0x61c>
    d91c:      	lsr	w8, w20, #16
    d920:      	ldrh	w8, [x0, w8, uxtw #1]
    d924:      	and	w9, w20, #0xffff
    d928:      	ldrh	w9, [x0, w9, uxtw #1]
    d92c:      	eor	w8, w8, #0xffff
    d930:      	add	w8, w9, w8
    d934:      	mov	w9, #0x8001             // =32769
    d938:      	movk	w9, #0x8000, lsl #16
    d93c:      	umull	x9, w8, w9
    d940:      	lsr	x9, x9, #47
    d944:      	sub	w9, w9, w9, lsl #16
    d948:      	add	w21, w8, w9
    d94c:      	bl	0x6c60 <free@plt>
    d950:      	cmp	w21, #0x10
    d954:      	b.ne	0xdf34 <mf_enhanced_auth_static_s1+0xc64>
    d958:      	mov	w0, w19
    d95c:      	mov	w1, w20
    d960:      	str	w20, [sp, #0x3c]
    d964:      	bl	0x6b10 <nonce_distance@plt>
    d968:      	ldr	x8, [x22]
    d96c:      	ldr	x9, [sp, #0x58]
    d970:      	mov	w22, #0x22c0            // =8896
    d974:      	mov	w20, #0xc9c0            // =51648
    d978:      	mov	w25, #0xc8b0            // =51376
    d97c:      	mov	w27, #0xe458            // =58456
    d980:      	mov	x21, xzr
    d984:      	movk	w22, #0xf, lsl #16
    d988:      	movk	w20, #0x6, lsl #16
    d98c:      	movk	w25, #0x3, lsl #16
    d990:      	movk	w27, #0x1, lsl #16
    d994:      	add	x24, sp, #0x80
    d998:      	mov	w19, #0xd938            // =55608
    d99c:      	add	x28, sp, #0x74
    d9a0:      	str	w0, [x8, x9, lsl #2]
    d9a4:      	ldrb	w26, [x28, x21]
    d9a8:      	mov	x0, x23
    d9ac:      	mov	w2, wzr
    d9b0:      	mov	w1, w26
    d9b4:      	bl	0x68f0 <crypto1_byte@plt>
    d9b8:      	eor	w8, w0, w26
    d9bc:      	strb	w8, [x24, x21]
    d9c0:      	ldr	w8, [x23]
    d9c4:      	mov	w0, w26
    d9c8:      	and	x9, x8, #0xf
    d9cc:      	ubfx	w10, w8, #4, #4
    d9d0:      	lsr	w9, w22, w9
    d9d4:      	lsr	w10, w20, w10
    d9d8:      	and	w9, w9, #0x10
    d9dc:      	bfxil	w9, w10, #0, #4
    d9e0:      	ubfx	w10, w8, #8, #4
    d9e4:      	lsr	w10, w25, w10
    d9e8:      	bfxil	w9, w10, #0, #3
    d9ec:      	ubfx	w10, w8, #12, #4
    d9f0:      	ubfx	w8, w8, #16, #4
    d9f4:      	lsr	w10, w27, w10
    d9f8:      	bfxil	w9, w10, #0, #2
    d9fc:      	lsr	w8, w19, w8
    da00:      	bfxil	w9, w8, #0, #1
    da04:      	mov	w8, #0xe80a             // =59402
    da08:      	movk	w8, #0xec57, lsl #16
    da0c:      	lsr	w22, w8, w9
    da10:      	bl	0x6980 <oddparity@plt>
    da14:      	and	w8, w22, #0x1
    da18:      	eor	w8, w8, w0
    da1c:      	add	x9, sp, #0x78
    da20:      	mov	w22, #0x22c0            // =8896
    da24:      	strb	w8, [x9, x21]
    da28:      	add	x21, x21, #0x1
    da2c:      	movk	w22, #0xf, lsl #16
    da30:      	cmp	x21, #0x4
    da34:      	b.ne	0xd9a4 <mf_enhanced_auth_static_s1+0x6d4>
    da38:      	ldr	w0, [sp, #0x3c]
    da3c:      	mov	w1, #0x20               // =32
    da40:      	bl	0x6ae0 <prng_successor@plt>
    da44:      	ldp	x28, x19, [sp, #0x10]
    da48:      	mov	w26, w0
    da4c:      	mov	x21, xzr
    da50:      	mov	w24, #0xd938            // =55608
    da54:      	mov	w1, #0x8                // =8
    da58:      	mov	w0, w26
    da5c:      	bl	0x6ae0 <prng_successor@plt>
    da60:      	mov	w26, w0
    da64:      	mov	x0, x23
    da68:      	mov	w1, wzr
    da6c:      	mov	w2, wzr
    da70:      	bl	0x68f0 <crypto1_byte@plt>
    da74:      	eor	w8, w0, w26
    da78:      	strb	w8, [x28, x21]
    da7c:      	ldr	w8, [x23]
    da80:      	mov	w0, w26
    da84:      	and	x9, x8, #0xf
    da88:      	ubfx	w10, w8, #4, #4
    da8c:      	lsr	w9, w22, w9
    da90:      	lsr	w10, w20, w10
    da94:      	and	w9, w9, #0x10
    da98:      	bfxil	w9, w10, #0, #4
    da9c:      	ubfx	w10, w8, #8, #4
    daa0:      	lsr	w10, w25, w10
    daa4:      	bfxil	w9, w10, #0, #3
    daa8:      	ubfx	w10, w8, #12, #4
    daac:      	ubfx	w8, w8, #16, #4
    dab0:      	lsr	w10, w27, w10
    dab4:      	bfxil	w9, w10, #0, #2
    dab8:      	lsr	w8, w24, w8
    dabc:      	bfxil	w9, w8, #0, #1
    dac0:      	mov	w8, #0xe80a             // =59402
    dac4:      	movk	w8, #0xec57, lsl #16
    dac8:      	lsr	w22, w8, w9
    dacc:      	bl	0x6980 <oddparity@plt>
    dad0:      	and	w8, w22, #0x1
    dad4:      	eor	w8, w8, w0
    dad8:      	mov	w22, #0x22c0            // =8896
    dadc:      	strb	w8, [x19, x21]
    dae0:      	add	x21, x21, #0x1
    dae4:      	movk	w22, #0xf, lsl #16
    dae8:      	cmp	x21, #0x4
    daec:      	b.ne	0xda54 <mf_enhanced_auth_static_s1+0x784>
    daf0:      	ldr	x21, [sp, #0x68]
    daf4:      	mov	w1, #0x4                // =4
    daf8:      	mov	w2, wzr
    dafc:      	mov	x0, x21
    db00:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    db04:      	add	x1, sp, #0x80
    db08:      	add	x3, sp, #0x78
    db0c:      	add	x4, sp, #0x1a8
    db10:      	add	x6, sp, #0xa0
    db14:      	mov	w2, #0x40               // =64
    db18:      	mov	w5, #0x108              // =264
    db1c:      	mov	x0, x21
    db20:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    db24:      	cmp	w0, #0x20
    db28:      	add	x28, sp, #0x9c
    db2c:      	b.ne	0xdbd4 <mf_enhanced_auth_static_s1+0x904>
    db30:      	mov	w1, #0x20               // =32
    db34:      	mov	w0, w26
    db38:      	bl	0x6ae0 <prng_successor@plt>
    db3c:      	mov	w24, w0
    db40:      	mov	x0, x23
    db44:      	mov	w1, wzr
    db48:      	mov	w2, wzr
    db4c:      	bl	0x69f0 <crypto1_word@plt>
    db50:      	ldrb	w8, [sp, #0x1a8]
    db54:      	ldrb	w9, [sp, #0x1a9]
    db58:      	ldrb	w10, [sp, #0x1aa]
    db5c:      	ldrb	w11, [sp, #0x1ab]
    db60:      	bfi	x9, x8, #8, #8
    db64:      	bfi	x10, x9, #8, #16
    db68:      	bfi	x11, x10, #8, #24
    db6c:      	mov	w8, w0
    db70:      	eor	x8, x11, x8
    db74:      	cmp	x8, w24, uxtw
    db78:      	b.ne	0xdbec <mf_enhanced_auth_static_s1+0x91c>
    db7c:      	ldp	x8, x27, [sp, #0x58]
    db80:      	mov	w19, #0x22c0            // =8896
    db84:      	mov	w20, #0xc9c0            // =51648
    db88:      	mov	w25, #0xc8b0            // =51376
    db8c:      	ldr	w21, [x27, #0xc]
    db90:      	add	x8, x8, #0x1
    db94:      	mov	w26, #0xe458            // =58456
    db98:      	movk	w19, #0xf, lsl #16
    db9c:      	cmp	x8, x21
    dba0:      	movk	w20, #0x6, lsl #16
    dba4:      	movk	w25, #0x3, lsl #16
    dba8:      	movk	w26, #0x1, lsl #16
    dbac:      	add	x22, sp, #0x98
    dbb0:      	str	x8, [sp, #0x58]
    dbb4:      	b.lo	0xd77c <mf_enhanced_auth_static_s1+0x4ac>
    dbb8:      	ldr	w28, [sp, #0xc]
    dbbc:      	b	0xdc1c <mf_enhanced_auth_static_s1+0x94c>
    dbc0:      	adrp	x1, 0x31000 <combrute+0x70>
    dbc4:      	add	x1, x1, #0xdce
    dbc8:      	mov	x0, x21
    dbcc:      	bl	0x6b50 <nfc_perror@plt>
    dbd0:      	b	0xdc0c <mf_enhanced_auth_static_s1+0x93c>
    dbd4:      	adrp	x8, 0x38000
    dbd8:      	ldr	x8, [x8, #0xe20]
    dbdc:      	adrp	x0, 0x31000 <combrute+0x70>
    dbe0:      	add	x0, x0, #0xf2b
    dbe4:      	mov	w1, #0x23               // =35
    dbe8:      	b	0xdc00 <mf_enhanced_auth_static_s1+0x930>
    dbec:      	adrp	x8, 0x38000
    dbf0:      	ldr	x8, [x8, #0xe20]
    dbf4:      	adrp	x0, 0x31000 <combrute+0x70>
    dbf8:      	add	x0, x0, #0xf4f
    dbfc:      	mov	w1, #0x2f               // =47
    dc00:      	add	x3, x8, #0x130
    dc04:      	mov	w2, #0x1                // =1
    dc08:      	bl	0x6c40 <fwrite@plt>
    dc0c:      	mov	w0, #-0x1               // =-1
    dc10:      	ldr	x20, [sp, #0x50]
    dc14:      	b	0xd474 <mf_enhanced_auth_static_s1+0x1a4>
    dc18:      	mov	w21, wzr
    dc1c:      	mov	x19, x27
    dc20:      	ldr	x27, [x27]
    dc24:      	adrp	x3, 0x38000
    dc28:      	ldr	x3, [x3, #0xff8]
    dc2c:      	cmp	w21, #0x0
    dc30:      	mov	w1, w21
    dc34:      	mov	w2, #0x4                // =4
    dc38:      	mov	x0, x27
    dc3c:      	cinc	w22, w21, lt
    dc40:      	bl	0x66f0 <qsort@plt>
    dc44:      	and	w8, w21, #0x1
    dc48:      	add	w8, w8, w22, asr #1
    dc4c:      	sub	w8, w8, #0x1
    dc50:      	ldr	w8, [x27, w8, sxtw #2]
    dc54:      	str	w8, [x19, #0x8]
    dc58:      	cmp	w28, #0x72
    dc5c:      	b.ne	0xdf80 <mf_enhanced_auth_static_s1+0xcb0>
    dc60:      	ldr	w8, [sp, #0x38]
    dc64:      	add	x0, sp, #0x9c
    dc68:      	mov	w1, #0x2                // =2
    dc6c:      	str	w24, [sp, #0x3c]
    dc70:      	tst	w8, #0x1
    dc74:      	mov	w8, #0x60               // =96
    dc78:      	cinc	w8, w8, eq
    dc7c:      	strb	w8, [sp, #0x9c]
    dc80:      	ldr	w8, [sp, #0x34]
    dc84:      	strb	w8, [sp, #0x9d]
    dc88:      	bl	0x6820 <iso14443a_crc_append@plt>
    dc8c:      	mov	w19, #0x22c0            // =8896
    dc90:      	mov	w20, #0xc9c0            // =51648
    dc94:      	mov	w21, #0xc8b0            // =51376
    dc98:      	mov	w27, #0xe458            // =58456
    dc9c:      	mov	w26, #0xe80a            // =59402
    dca0:      	mov	x22, xzr
    dca4:      	mov	w28, #0xd938            // =55608
    dca8:      	add	x24, sp, #0x88
    dcac:      	movk	w19, #0xf, lsl #16
    dcb0:      	movk	w20, #0x6, lsl #16
    dcb4:      	movk	w21, #0x3, lsl #16
    dcb8:      	movk	w27, #0x1, lsl #16
    dcbc:      	movk	w26, #0xec57, lsl #16
    dcc0:      	mov	x0, x23
    dcc4:      	mov	w1, wzr
    dcc8:      	mov	w2, wzr
    dccc:      	bl	0x68f0 <crypto1_byte@plt>
    dcd0:      	add	x8, sp, #0x9c
    dcd4:      	ldrb	w8, [x8, x22]
    dcd8:      	add	x10, sp, #0x98
    dcdc:      	eor	w9, w8, w0
    dce0:      	strb	w9, [x10, x22]
    dce4:      	ldr	w9, [x23]
    dce8:      	mov	w0, w8
    dcec:      	and	x10, x9, #0xf
    dcf0:      	ubfx	w11, w9, #4, #4
    dcf4:      	lsr	w10, w19, w10
    dcf8:      	lsr	w11, w20, w11
    dcfc:      	and	w10, w10, #0x10
    dd00:      	bfxil	w10, w11, #0, #4
    dd04:      	ubfx	w11, w9, #8, #4
    dd08:      	lsr	w11, w21, w11
    dd0c:      	bfxil	w10, w11, #0, #3
    dd10:      	ubfx	w11, w9, #12, #4
    dd14:      	ubfx	w9, w9, #16, #4
    dd18:      	lsr	w11, w27, w11
    dd1c:      	bfxil	w10, w11, #0, #2
    dd20:      	lsr	w9, w28, w9
    dd24:      	bfxil	w10, w9, #0, #1
    dd28:      	lsr	w25, w26, w10
    dd2c:      	bl	0x6980 <oddparity@plt>
    dd30:      	and	w8, w25, #0x1
    dd34:      	eor	w8, w8, w0
    dd38:      	strb	w8, [x24, x22]
    dd3c:      	add	x22, x22, #0x1
    dd40:      	cmp	x22, #0x4
    dd44:      	b.ne	0xdcc0 <mf_enhanced_auth_static_s1+0x9f0>
    dd48:      	ldr	x19, [sp, #0x68]
    dd4c:      	add	x1, sp, #0x98
    dd50:      	add	x3, sp, #0x88
    dd54:      	add	x4, sp, #0x1a8
    dd58:      	add	x6, sp, #0xa0
    dd5c:      	mov	w2, #0x20               // =32
    dd60:      	mov	w5, #0x108              // =264
    dd64:      	mov	x0, x19
    dd68:      	bl	0x6660 <nfc_initiator_transceive_bits@plt>
    dd6c:      	tbnz	w0, #0x1f, 0xdef0 <mf_enhanced_auth_static_s1+0xc20>
    dd70:      	mov	w1, #0x4                // =4
    dd74:      	mov	w2, #0x1                // =1
    dd78:      	mov	x0, x19
    dd7c:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    dd80:      	tbnz	w0, #0x1f, 0xdf08 <mf_enhanced_auth_static_s1+0xc38>
    dd84:      	mov	w1, #0x3                // =3
    dd88:      	mov	w2, #0x1                // =1
    dd8c:      	mov	x0, x19
    dd90:      	bl	0x6800 <nfc_device_set_property_bool@plt>
    dd94:      	tbnz	w0, #0x1f, 0xdf24 <mf_enhanced_auth_static_s1+0xc54>
    dd98:      	ldrb	w8, [sp, #0x1a9]
    dd9c:      	ldrb	w0, [sp, #0x1a8]
    dda0:      	ldrb	w9, [sp, #0x1aa]
    dda4:      	ldrb	w19, [sp, #0x1ab]
    dda8:      	bfi	w8, w0, #8, #24
    ddac:      	bfi	w9, w8, #8, #24
    ddb0:      	bfi	w19, w9, #8, #24
    ddb4:      	bl	0x6980 <oddparity@plt>
    ddb8:      	ldrb	w8, [sp, #0xa0]
    ddbc:      	ldr	x20, [sp, #0x60]
    ddc0:      	cmp	w8, w0, uxtb
    ddc4:      	cset	w8, ne
    ddc8:      	strb	w8, [x20, #0x14]
    ddcc:      	ldrb	w0, [sp, #0x1a9]
    ddd0:      	bl	0x6980 <oddparity@plt>
    ddd4:      	ldrb	w8, [sp, #0xa1]
    ddd8:      	cmp	w8, w0, uxtb
    dddc:      	cset	w8, ne
    dde0:      	strb	w8, [x20, #0x15]
    dde4:      	ldrb	w0, [sp, #0x1aa]
    dde8:      	bl	0x6980 <oddparity@plt>
    ddec:      	ldrb	w8, [sp, #0xa2]
    ddf0:      	ldr	w10, [sp, #0x24]
    ddf4:      	mov	w9, #0x40               // =64
    ddf8:      	cmp	w8, w0, uxtb
    ddfc:      	ldr	w0, [sp, #0x3c]
    de00:      	cset	w8, ne
    de04:      	tst	w10, #0x1
    de08:      	cinc	w1, w9, ne
    de0c:      	strb	w8, [x20, #0x16]
    de10:      	bl	0x6ae0 <prng_successor@plt>
    de14:      	eor	w22, w0, w19
    de18:      	adrp	x19, 0x38000
    de1c:      	ldr	x19, [x19, #0xe20]
    de20:      	mov	w21, w0
    de24:      	add	x0, x19, #0x98
    de28:      	bl	0x6830 <fflush@plt>
    de2c:      	ldr	x8, [sp, #0x48]
    de30:      	mov	w0, w22
    de34:      	ldr	w8, [x8, #0x144]
    de38:      	eor	w1, w8, w21
    de3c:      	bl	0x6850 <lfsr_recovery32@plt>
    de40:      	ldr	x28, [sp, #0x28]
    de44:      	mov	w25, #0x1759            // =5977
    de48:      	mov	x22, x0
    de4c:      	mov	w20, wzr
    de50:      	movk	w25, #0xd1b7, lsl #16
    de54:      	mov	w26, #0x2710            // =10000
    de58:      	mov	x24, x0
    de5c:      	ldr	w8, [x24]
    de60:      	cbnz	w8, 0xdea4 <mf_enhanced_auth_static_s1+0xbd4>
    de64:      	ldr	w8, [x24, #0x4]
    de68:      	cbnz	w8, 0xdea4 <mf_enhanced_auth_static_s1+0xbd4>
    de6c:      	b	0xdf4c <mf_enhanced_auth_static_s1+0xc7c>
    de70:      	ldr	x0, [x28]
    de74:      	add	w8, w8, w26
    de78:      	lsl	x1, x8, #3
    de7c:      	str	w8, [x28, #0x8]
    de80:      	bl	0x6580 <realloc@plt>
    de84:      	str	x0, [x28]
    de88:      	cbz	x0, 0xdfa0 <mf_enhanced_auth_static_s1+0xcd0>
    de8c:      	ldr	x8, [sp, #0x90]
    de90:      	add	x24, x24, #0x8
    de94:      	str	x8, [x0, w20, uxtw #3]
    de98:      	add	w20, w20, #0x1
    de9c:      	ldr	w8, [x24]
    dea0:      	cbz	w8, 0xde64 <mf_enhanced_auth_static_s1+0xb94>
    dea4:      	ldr	x8, [sp, #0x48]
    dea8:      	umull	x9, w20, w25
    deac:      	lsr	x9, x9, #45
    deb0:      	mov	x0, x24
    deb4:      	ldr	w8, [x8, #0x144]
    deb8:      	mov	w2, wzr
    debc:      	mul	w27, w9, w26
    dec0:      	eor	w1, w8, w21
    dec4:      	bl	0x6c20 <lfsr_rollback_word@plt>
    dec8:      	add	x1, sp, #0x90
    decc:      	mov	x0, x24
    ded0:      	bl	0x65a0 <crypto1_get_lfsr@plt>
    ded4:      	ldr	w8, [x28, #0x8]
    ded8:      	cmp	w27, w20
    dedc:      	b.eq	0xde70 <mf_enhanced_auth_static_s1+0xba0>
    dee0:      	cmp	w20, w8
    dee4:      	b.hs	0xde70 <mf_enhanced_auth_static_s1+0xba0>
    dee8:      	ldr	x0, [x28]
    deec:      	b	0xde8c <mf_enhanced_auth_static_s1+0xbbc>
    def0:      	adrp	x8, 0x38000
    def4:      	ldr	x8, [x8, #0xe20]
    def8:      	adrp	x0, 0x31000 <combrute+0x70>
    defc:      	add	x0, x0, #0xf7f
    df00:      	mov	w1, #0x2b               // =43
    df04:      	b	0xdc00 <mf_enhanced_auth_static_s1+0x930>
    df08:      	adrp	x1, 0x31000 <combrute+0x70>
    df0c:      	add	x1, x1, #0xfab
    df10:      	b	0xdf2c <mf_enhanced_auth_static_s1+0xc5c>
    df14:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    df18:      	add	x0, x0, #0xd99
    df1c:      	bl	0x6a10 <puts@plt>
    df20:      	b	0xdc0c <mf_enhanced_auth_static_s1+0x93c>
    df24:      	adrp	x1, 0x31000 <combrute+0x70>
    df28:      	add	x1, x1, #0xfd9
    df2c:      	mov	x0, x19
    df30:      	b	0xdbcc <mf_enhanced_auth_static_s1+0x8fc>
    df34:      	adrp	x0, 0x33000 <OddByteParity+0x1678>
    df38:      	add	x0, x0, #0xd71
    df3c:      	bl	0x6a10 <puts@plt>
    df40:      	mov	w0, #0x7961             // =31073
    df44:      	movk	w0, #0xfffe, lsl #16
    df48:      	b	0xdc10 <mf_enhanced_auth_static_s1+0x940>
    df4c:      	mov	x0, x22
    df50:      	bl	0x6c60 <free@plt>
    df54:      	mov	w1, #0x2                // =2
    df58:      	mov	w0, w21
    df5c:      	bl	0x6ae0 <prng_successor@plt>
    df60:      	cbz	w20, 0xdf80 <mf_enhanced_auth_static_s1+0xcb0>
    df64:      	ldr	x0, [x28]
    df68:      	mov	w8, w20
    df6c:      	lsl	x1, x8, #3
    df70:      	str	w20, [x28, #0x8]
    df74:      	bl	0x6580 <realloc@plt>
    df78:      	str	x0, [x28]
    df7c:      	cbz	x0, 0xdfa0 <mf_enhanced_auth_static_s1+0xcd0>
    df80:      	mov	x0, x23
    df84:      	bl	0x68a0 <crypto1_destroy@plt>
    df88:      	adrp	x8, 0x38000
    df8c:      	ldr	x8, [x8, #0xe20]
    df90:      	add	x0, x8, #0x98
    df94:      	bl	0x6830 <fflush@plt>
    df98:      	mov	w0, wzr
    df9c:      	b	0xdc10 <mf_enhanced_auth_static_s1+0x940>
    dfa0:      	adrp	x0, 0x32000 <OddByteParity+0x678>
    dfa4:      	add	x3, x19, #0x130
    dfa8:      	add	x0, x0, #0x2dc
    dfac:      	mov	w1, #0x33               // =51
    dfb0:      	b	0xdc04 <mf_enhanced_auth_static_s1+0x934>
    dfb4:      	bl	0x6860 <__stack_chk_fail@plt>
