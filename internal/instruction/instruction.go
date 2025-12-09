package instruction

import (
	"fmt"
	"strconv"
	"strings"
)

// Instruction representa uma instrução do Mark I
// Formato: XXXX YYYY ZZ
// XXXX = endereço 1 (4 dígitos decimais)
// YYYY = endereço 2 ou constante (4 dígitos decimais)
// ZZ = código de operação (2 dígitos decimais)
type Instruction struct {
	Addr1  int    // XXXX
	Addr2  int    // YYYY
	OpCode OpCode // ZZ
	Raw    string // Representação crua (numérica)
}

// Parse converte uma string numérica em uma instrução
// Formato esperado: "XXXXYYYYYYZZ" ou "XXXX YYYY ZZ"
func Parse(s string) (*Instruction, error) {
	// Remove espaços e normaliza
	s = strings.ReplaceAll(s, " ", "")
	s = strings.TrimSpace(s)
	
	// Deve ter exatamente 10 dígitos
	if len(s) != 10 {
		return nil, fmt.Errorf("instrução deve ter 10 dígitos, recebeu %d: %s", len(s), s)
	}
	
	// Verifica se são todos dígitos
	for _, c := range s {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("instrução deve conter apenas dígitos: %s", s)
		}
	}
	
	// Extrai os componentes
	addr1Str := s[0:4]
	addr2Str := s[4:8]
	opCodeStr := s[8:10]
	
	addr1, err := strconv.Atoi(addr1Str)
	if err != nil {
		return nil, fmt.Errorf("endereço 1 inválido: %s", addr1Str)
	}
	
	addr2, err := strconv.Atoi(addr2Str)
	if err != nil {
		return nil, fmt.Errorf("endereço 2 inválido: %s", addr2Str)
	}
	
	opCodeInt, err := strconv.Atoi(opCodeStr)
	if err != nil {
		return nil, fmt.Errorf("opcode inválido: %s", opCodeStr)
	}
	
	opCode := OpCode(opCodeInt)
	if !opCode.IsValid() {
		return nil, fmt.Errorf("opcode desconhecido: %02d", opCodeInt)
	}
	
	return &Instruction{
		Addr1:  addr1,
		Addr2:  addr2,
		OpCode: opCode,
		Raw:    s,
	}, nil
}

// String retorna a representação numérica da instrução (modo raiz)
func (i *Instruction) String() string {
	return fmt.Sprintf("%04d%04d%02d", i.Addr1, i.Addr2, i.OpCode)
}

// StringFormatted retorna a representação formatada (mais legível)
func (i *Instruction) StringFormatted() string {
	return fmt.Sprintf("%04d %04d %02d", i.Addr1, i.Addr2, i.OpCode)
}

// Explain retorna uma explicação da instrução (modo pedagógico)
func (i *Instruction) Explain() string {
	explanation := fmt.Sprintf("╔════════════════════════════════════════════════════════════════╗\n")
	explanation += fmt.Sprintf("║ INSTRUÇÃO: %s                                        ║\n", i.StringFormatted())
	explanation += fmt.Sprintf("╠════════════════════════════════════════════════════════════════╣\n")
	explanation += fmt.Sprintf("║ Endereço 1 (XXXX): %04d                                       ║\n", i.Addr1)
	explanation += fmt.Sprintf("║ Endereço 2 (YYYY): %04d                                       ║\n", i.Addr2)
	explanation += fmt.Sprintf("║ OpCode (ZZ):       %02d                                         ║\n", i.OpCode)
	explanation += fmt.Sprintf("╠════════════════════════════════════════════════════════════════╣\n")
	explanation += fmt.Sprintf("║ Operação: %-52s ║\n", i.OpCode.String())
	explanation += fmt.Sprintf("║                                                                ║\n")
	
	// Quebra a descrição em linhas de no máximo 62 caracteres
	desc := i.OpCode.Description()
	words := strings.Fields(desc)
	line := ""
	for _, word := range words {
		if len(line)+len(word)+1 > 62 {
			explanation += fmt.Sprintf("║ %-62s ║\n", line)
			line = word
		} else {
			if line != "" {
				line += " "
			}
			line += word
		}
	}
	if line != "" {
		explanation += fmt.Sprintf("║ %-62s ║\n", line)
	}
	
	explanation += fmt.Sprintf("╚════════════════════════════════════════════════════════════════╝")
	return explanation
}
