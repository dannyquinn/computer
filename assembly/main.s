.setcpu "65C02"
.segment "rom"

; Test program to ensure the CPU, ROM & 2 IO controllers have connectivity.

IO1_PORTB   = $8040
IO1_PORTA   = $8041
IO1_DDRB    = $8042
IO1_DDRA    = $8043

IO2_PORTB   = $8080
IO2_PORTA   = $8081
IO2_DDRB    = $8082
IO2_DDRA    = $8083

rom:
    LDA #$FF            

    STA IO1_DDRB        ; Set all pins on both chips to output
    STA IO1_DDRA
    STA IO2_DDRB
    STA IO2_DDRA

    STA IO1_PORTB       ; set all pins high
    STA IO1_PORTA
    STA IO2_PORTB
    STA IO2_PORTA
    

loop:
    JMP loop

.segment "bios"
bios:

.segment "woz"
woz:
.segment "vectors"
    .word $0000
    .word rom
    .word $0000
