package main

import (
	"fmt"
)

type addrMode uint8

const (
	modeImp addrMode = iota // Implied (1 byte)
	modeAcc                 // Accumulator (1 byte)
	modeImm                 // Immediate (2 bytes)
	modeZp                  // Zero Page (2 bytes)
	modeZpX                 // Zero Page,X (2 bytes)
	modeZpY                 // Zero Page,Y (2 bytes)
	modeZpI                 // Zero Page, indirect (2 bytes)
	modeIzX                 // Indexed Indirect (2 bytes)
	modeIzY                 // Indexed Indirect (2 bytes)
	modeAbs                 // Absolute (3 bytes)
	modeAbX                 // Absolute,X (3 bytes)
	modeAbY                 // Absolute,Y (3 bytes)
	modeInd                 // Absolute indirect (3 bytes)
	modeIaX                 // Absolute indexed indirect (3 bytes)
	modeRel                 // Relative branch (2 bytes)
	modeZpR                 // Zero Page relative (3 bytes)
)

type opCodeInfo struct {
	mnemonic string
	mode     addrMode
}

type disassembler struct {
	active      bool
	opAddr      uint16
	opcode      byte
	info        opCodeInfo
	neededBytes int
	operands    []byte
}

func (d *disassembler) step(addr uint16, data byte, isRead bool, isSync bool) string {
	if !isRead {
		return ""
	}

	if isSync {
		info := w65c02Table[data]
		needed := operandCount(info.mode)
		if needed == 0 {
			d.active = false
			return formatInstruction(addr, info, nil)
		}

		d.active = true
		d.opAddr = addr
		d.opcode = data 
		d.info = info
		d.neededBytes = needed
		d.operands = d.operands[:0]
		return ""
	}

	if d.active && addr == d.opAddr+uint16(len(d.operands))+1 {
		d.operands = append(d.operands, data)
		if len(d.operands) == d.neededBytes {
			d.active = false
			return formatInstruction(d.opAddr, d.info, d.operands)
		}
	}
	return ""
}

func operandCount(m addrMode) int {
	switch m {
	case modeImp, modeAcc:
		return 0
	case modeImm, modeZp, modeZpX, modeZpY, modeZpI, modeIzX, modeIzY, modeRel:
		return 1
	default:
		return 2
	}
}

func formatInstruction(opAddr uint16, info opCodeInfo, ops []byte) string {
	switch info.mode {
	case modeImp:
		return info.mnemonic
	case modeAcc:
		return fmt.Sprintf("%s A", info.mnemonic)
	case modeImm:
		return fmt.Sprintf("%s #$%02x", info.mnemonic, ops[0])
	case modeZp:
		return fmt.Sprintf("%s $%02x", info.mnemonic, ops[0])
	case modeZpY:
		return fmt.Sprintf("%s $%02x,Y", info.mnemonic, ops[0])
	case modeZpI:
		return fmt.Sprintf("%s ($%02x)", info.mnemonic, ops[0])
	case modeIzX:
		return fmt.Sprintf("%s ($%02x,X)", info.mnemonic, ops[0])
	case modeIzY:
		return fmt.Sprintf("%s ($%02x),Y", info.mnemonic, ops[0])
	case modeAbs:
		target := uint16(ops[0]) | (uint16(ops[1]) << 8)
		return fmt.Sprintf("%s $%04x", info.mnemonic, target)
	case modeAbX:
		target := uint16(ops[0]) | (uint16(ops[1]) << 8)
		return fmt.Sprintf("%s $%04x,X", info.mnemonic, target)
	case modeAbY:
		target := uint16(ops[0]) | (uint16(ops[1]) << 8)
		return fmt.Sprintf("%s $%04x,Y", info.mnemonic, target)
	case modeInd:
		target := uint16(ops[0]) | (uint16(ops[1]) << 8)
		return fmt.Sprintf("%s ($%04x)", info.mnemonic, target)
	case modeIaX:
		target := uint16(ops[0]) | (uint16(ops[1]) << 8)
		return fmt.Sprintf("%s ($%04x,X)", info.mnemonic, target)
	case modeRel:
		offset := int8(ops[0])
		target := uint16(int32(opAddr) + 2 + int32(offset))
		return fmt.Sprintf("%s $%04x", info.mnemonic, target)
	case modeZpR:
		offset := int8(ops[1])
		target := uint16(int32(opAddr) + 3 + int32(offset))
		return fmt.Sprintf("%s $%02x,$%04x", info.mnemonic, ops[0], target)
	default:
		return "???"
	}
}

var w65c02Table = [256]opCodeInfo{
	// 0x00 - 0x0F
	{"BRK", modeImp}, {"ORA", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"TSB", modeZp}, {"ORA", modeZp}, {"ASL", modeZp}, {"RMB0", modeZp},
	{"PHP", modeImp}, {"ORA", modeImm}, {"ASL", modeAcc}, {"NOP", modeImp},
	{"TSB", modeAbs}, {"ORA", modeAbs}, {"ASL", modeAbs}, {"BBR0", modeZpR},
	// 0x10 - 0x1F
	{"BPL", modeRel}, {"ORA", modeIzY}, {"ORA", modeZpI}, {"NOP", modeImp},
	{"TRB", modeZp}, {"ORA", modeZpX}, {"ASL", modeZpX}, {"RMB1", modeZp},
	{"CLC", modeImp}, {"ORA", modeAbY}, {"INC", modeAcc}, {"NOP", modeImp},
	{"TRB", modeAbs}, {"ORA", modeAbX}, {"ASL", modeAbX}, {"BBR1", modeZpR},
	// 0x20 - 0x2F
	{"JSR", modeAbs}, {"AND", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"BIT", modeZp}, {"AND", modeZp}, {"ROL", modeZp}, {"RMB2", modeZp},
	{"PLP", modeImp}, {"AND", modeImm}, {"ROL", modeAcc}, {"NOP", modeImp},
	{"BIT", modeAbs}, {"AND", modeAbs}, {"ROL", modeAbs}, {"BBR2", modeZpR},
	// 0x30 - 0x3F
	{"BMI", modeRel}, {"AND", modeIzY}, {"AND", modeZpI}, {"NOP", modeImp},
	{"BIT", modeZpX}, {"AND", modeZpX}, {"ROL", modeZpX}, {"RMB3", modeZp},
	{"SEC", modeImp}, {"AND", modeAbY}, {"DEC", modeAcc}, {"NOP", modeImp},
	{"BIT", modeAbX}, {"AND", modeAbX}, {"ROL", modeAbX}, {"BBR3", modeZpR},
	// 0x40 - 0x4F
	{"RTI", modeImp}, {"EOR", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"NOP", modeZp}, {"EOR", modeZp}, {"LSR", modeZp}, {"RMB4", modeZp},
	{"PHA", modeImp}, {"EOR", modeImm}, {"LSR", modeAcc}, {"NOP", modeImp},
	{"JMP", modeAbs}, {"EOR", modeAbs}, {"LSR", modeAbs}, {"BBR4", modeZpR},
	// 0x50 - 0x5F
	{"BVC", modeRel}, {"EOR", modeIzY}, {"EOR", modeZpI}, {"NOP", modeImp},
	{"NOP", modeZpX}, {"EOR", modeZpX}, {"LSR", modeZpX}, {"RMB5", modeZp},
	{"CLI", modeImp}, {"EOR", modeAbY}, {"PHY", modeImp}, {"NOP", modeImp},
	{"NOP", modeAbs}, {"EOR", modeAbX}, {"LSR", modeAbX}, {"BBR5", modeZpR},
	// 0x60 - 0x6F
	{"RTS", modeImp}, {"ADC", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"STZ", modeZp}, {"ADC", modeZp}, {"ROR", modeZp}, {"RMB6", modeZp},
	{"PLA", modeImp}, {"ADC", modeImm}, {"ROR", modeAcc}, {"NOP", modeImp},
	{"JMP", modeInd}, {"ADC", modeAbs}, {"ROR", modeAbs}, {"BBR6", modeZpR},
	// 0x70 - 0x7F
	{"BVS", modeRel}, {"ADC", modeIzY}, {"ADC", modeZpI}, {"NOP", modeImp},
	{"STZ", modeZpX}, {"ADC", modeZpX}, {"ROR", modeZpX}, {"RMB7", modeZp},
	{"SEI", modeImp}, {"ADC", modeAbY}, {"PLY", modeImp}, {"NOP", modeImp},
	{"JMP", modeIaX}, {"ADC", modeAbX}, {"ROR", modeAbX}, {"BBR7", modeZpR},
	// 0x80 - 0x8F
	{"BRA", modeRel}, {"STA", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"STY", modeZp}, {"STA", modeZp}, {"STX", modeZp}, {"SMB0", modeZp},
	{"DEY", modeImp}, {"BIT", modeImm}, {"TXA", modeImp}, {"NOP", modeImp},
	{"STY", modeAbs}, {"STA", modeAbs}, {"STX", modeAbs}, {"BBS0", modeZpR},
	// 0x90 - 0x9F
	{"BCC", modeRel}, {"STA", modeIzY}, {"STA", modeZpI}, {"NOP", modeImp},
	{"STY", modeZpX}, {"STA", modeZpX}, {"STX", modeZpY}, {"SMB1", modeZp},
	{"TYA", modeImp}, {"STA", modeAbY}, {"TXS", modeImp}, {"NOP", modeImp},
	{"STZ", modeAbs}, {"STA", modeAbX}, {"STZ", modeAbX}, {"BBS1", modeZpR},
	// 0xA0 - 0xAF
	{"LDY", modeImm}, {"LDA", modeIzX}, {"LDX", modeImm}, {"NOP", modeImp},
	{"LDY", modeZp}, {"LDA", modeZp}, {"LDX", modeZp}, {"SMB2", modeZp},
	{"TAY", modeImp}, {"LDA", modeImm}, {"TAX", modeImp}, {"NOP", modeImp},
	{"LDY", modeAbs}, {"LDA", modeAbs}, {"LDX", modeAbs}, {"BBS2", modeZpR},
	// 0xB0 - 0xBF
	{"BCS", modeRel}, {"LDA", modeIzY}, {"LDA", modeZpI}, {"NOP", modeImp},
	{"LDY", modeZpX}, {"LDA", modeZpX}, {"LDX", modeZpY}, {"SMB3", modeZp},
	{"CLV", modeImp}, {"LDA", modeAbY}, {"TSX", modeImp}, {"NOP", modeImp},
	{"LDY", modeAbX}, {"LDA", modeAbX}, {"LDX", modeAbY}, {"BBS3", modeZpR},
	// 0xC0 - 0xCF
	{"CPY", modeImm}, {"CMP", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"CPY", modeZp}, {"CMP", modeZp}, {"DEC", modeZp}, {"SMB4", modeZp},
	{"INY", modeImp}, {"CMP", modeImm}, {"DEX", modeImp}, {"WAI", modeImp},
	{"CPY", modeAbs}, {"CMP", modeAbs}, {"DEC", modeAbs}, {"BBS4", modeZpR},
	// 0xD0 - 0xDF
	{"BNE", modeRel}, {"CMP", modeIzY}, {"CMP", modeZpI}, {"NOP", modeImp},
	{"NOP", modeZpX}, {"CMP", modeZpX}, {"DEC", modeZpX}, {"SMB5", modeZp},
	{"CLD", modeImp}, {"CMP", modeAbY}, {"PHX", modeImp}, {"STP", modeImp},
	{"NOP", modeAbs}, {"CMP", modeAbX}, {"DEC", modeAbX}, {"BBS5", modeZpR},
	// 0xE0 - 0xEF
	{"CPX", modeImm}, {"SBC", modeIzX}, {"NOP", modeImm}, {"NOP", modeImp},
	{"CPX", modeZp}, {"SBC", modeZp}, {"INC", modeZp}, {"SMB6", modeZp},
	{"INX", modeImp}, {"SBC", modeImm}, {"NOP", modeImp}, {"NOP", modeImp},
	{"CPX", modeAbs}, {"SBC", modeAbs}, {"INC", modeAbs}, {"BBS6", modeZpR},
	// 0xF0 - 0xFF
	{"BEQ", modeRel}, {"SBC", modeIzY}, {"SBC", modeZpI}, {"NOP", modeImp},
	{"NOP", modeZpX}, {"SBC", modeZpX}, {"INC", modeZpX}, {"SMB7", modeZp},
	{"SED", modeImp}, {"SBC", modeAbY}, {"PLX", modeImp}, {"NOP", modeImp},
	{"NOP", modeAbs}, {"SBC", modeAbX}, {"INC", modeAbX}, {"BBS7", modeZpR},
}
