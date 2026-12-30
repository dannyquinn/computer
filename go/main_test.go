package main

import "testing"

func TestDisassemble65C02(t *testing.T) {
	tests := []struct {
		name    string
		address uint16
		code    []byte
		want    string
	}{
		{"immediate", 0x8000, []byte{0xA9, 0x42}, "LDA #$42"},
		{"absolute little endian", 0x8000, []byte{0xAD, 0x34, 0x12}, "LDA $1234"},
		{"relative branch", 0x80FE, []byte{0xD0, 0xFE}, "BNE $80FE"},
		{"bit branch", 0x2000, []byte{0x0F, 0x10, 0xFC}, "BBR0 $10,$1FFF"},
		{"zero page indirect", 0x8000, []byte{0xB2, 0x20}, "LDA ($20)"},
		{"reserved nop", 0x8000, []byte{0x02, 0x7F}, "NOP #$7F"},
		{"implied nop", 0x8000, []byte{0xEA}, "NOP"},
		{"numbered bit instruction", 0x8000, []byte{0x67, 0x20}, "RMB6 $20"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := disassemble(test.address, test.code)
			if err != nil {
				t.Fatalf("disassemble() error = %v", err)
			}
			if got != test.want {
				t.Errorf("disassemble() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDisassembleRejectsIncompleteInstruction(t *testing.T) {
	_, err := disassemble(0x8000, []byte{0xAD, 0x34})
	if err == nil {
		t.Fatal("disassemble() accepted an incomplete instruction")
	}
}

func TestInstructionTraceAppendsDisassemblyToFinalOperand(t *testing.T) {
	var trace instructionTrace
	opcodePacket := testPacket(0x8400, 0xA9, true, true)
	operandPacket := testPacket(0x8401, 0xFF, true, false)

	if got, err := trace.observe(opcodePacket); err != nil || got != "" {
		t.Fatalf("opcode packet: got %q, error %v; want no disassembly", got, err)
	}
	got, err := trace.observe(operandPacket)
	if err != nil {
		t.Fatalf("operand packet: unexpected error: %v", err)
	}
	if want := "LDA #$FF"; got != want {
		t.Errorf("operand packet disassembly = %q, want %q", got, want)
	}
}

func testPacket(address uint16, data byte, read, isSync bool) []byte {
	packet := []byte{
		byte(address >> 9),
		byte(address >> 2),
		byte(address&0x03)<<5 | data>>3,
		(data & 0x07) << 4,
		0x80,
	}
	if read {
		packet[4] |= 0x02
	}
	if isSync {
		packet[4] |= 0x01
	}
	return packet
}
