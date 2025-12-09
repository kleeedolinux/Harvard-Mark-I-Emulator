package memory

import "fmt"

// Store representa a memória do Mark I: 72 registradores de 23 dígitos decimais
type Store struct {
	registers [72]*Register
}

// NewStore cria uma nova memória zerada
func NewStore() *Store {
	s := &Store{}
	for i := 0; i < 72; i++ {
		s.registers[i] = NewRegister()
	}
	return s
}

// Get retorna o registrador no endereço especificado
func (s *Store) Get(addr int) (*Register, error) {
	if addr < 0 || addr >= 72 {
		return nil, fmt.Errorf("endereço inválido: %d (deve estar entre 0-71)", addr)
	}
	return s.registers[addr], nil
}

// Set define o valor de um registrador
func (s *Store) Set(addr int, reg *Register) error {
	if addr < 0 || addr >= 72 {
		return fmt.Errorf("endereço inválido: %d (deve estar entre 0-71)", addr)
	}
	s.registers[addr].Set(reg)
	return nil
}

// Dump retorna uma representação de toda a memória
func (s *Store) Dump() string {
	result := "╔════════════════════════════════════════════════════════════════╗\n"
	result += "║              HARVARD MARK I - MEMORY DUMP                      ║\n"
	result += "╠════════════════════════════════════════════════════════════════╣\n"
	
	for i := 0; i < 72; i++ {
		if i%2 == 0 {
			result += fmt.Sprintf("║ [%02d] %s ", i, s.registers[i].String())
		} else {
			result += fmt.Sprintf("│ [%02d] %s ║\n", i, s.registers[i].String())
		}
	}
	
	result += "╚════════════════════════════════════════════════════════════════╝"
	return result
}

// DumpRange retorna uma representação de um intervalo de registradores
func (s *Store) DumpRange(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > 71 {
		end = 71
	}
	
	result := fmt.Sprintf("╔══════════════════════════════════════════════════════╗\n")
	result += fmt.Sprintf("║      REGISTERS %02d-%02d                              ║\n", start, end)
	result += fmt.Sprintf("╠══════════════════════════════════════════════════════╣\n")
	
	for i := start; i <= end; i++ {
		result += fmt.Sprintf("║ [%02d] %s ║\n", i, s.registers[i].String())
	}
	
	result += "╚══════════════════════════════════════════════════════╝"
	return result
}
