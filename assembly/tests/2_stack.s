.setcpu "65c02"
.include "../addresses.s"

.segment "rom"

rom:
    lda #$ff 
    sta IO1_DDRB 

    lda #$01

loop:
    jsr send_to_port
    ror 
    jmp loop

send_to_port:
    sta IO1_PORTB
    rts

.segment "bios"
bios:
.segment "woz"
woz:

.segment "vectors"
    .word $0000
    .word rom 
    .word $0000
