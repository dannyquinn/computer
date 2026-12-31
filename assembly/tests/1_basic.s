.setcpu "65C02"
.include "../addresses.s"

.segment "rom"

DDRB = IO1_DDRB
DDRA = IO1_DDRA
PORTB = IO1_PORTB
PORTA = IO1_PORTA 

;DDRB = IO2_DDRB
;DDRA = IO2_DDRA
;PORTB = IO2_PORTB
;PORTA = IO2_PORTA 

rom:
    lda #$ff 
    sta DDRB
    sta DDRA

Reset:
    ldx #$80        ; Port A starts at 10000000
    ldy #$01        ; Port B starts at 00000001

Loop:
    stx PORTB       ; Write X directly to Port A
    sty PORTA       ; Write Y directly to Port B
    
    txa
    lsr A           ; Shift Port A right
    tax

    tya
    asl A           ; Shift Port B left
    tay             ; Sets Zero flag when Y hits $00 on pass 8
    beq Reset       ; Reset both ports together

    bra Loop        ; 65C02 relative branch (faster & shorter than JMP)


.segment "bios"
bios:
.segment "woz"
woz:

.segment "vectors"
    .word $0000
    .word rom
    .word $0000



