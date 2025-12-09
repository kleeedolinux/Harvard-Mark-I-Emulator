package tape

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Tape representa uma fita perfurada do Mark I
type Tape struct {
	instructions []string // Cada linha é uma instrução numérica
	position     int      // Posição atual da leitura
	data         []string // Dados adicionais (para operações READ)
	dataPosition int      // Posição atual nos dados
}

// NewTape cria uma nova fita vazia
func NewTape() *Tape {
	return &Tape{
		instructions: make([]string, 0),
		position:     0,
		data:         make([]string, 0),
		dataPosition: 0,
	}
}

// LoadFromFile carrega uma fita de um arquivo
func LoadFromFile(filename string) (*Tape, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir arquivo: %w", err)
	}
	defer file.Close()
	
	tape := NewTape()
	scanner := bufio.NewScanner(file)
	inDataSection := false
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		// Ignora linhas vazias e comentários
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		
		// Seção de dados
		if strings.ToUpper(line) == "DATA:" {
			inDataSection = true
			continue
		}
		
		if inDataSection {
			tape.data = append(tape.data, line)
		} else {
			// Remove espaços da instrução
			instruction := strings.ReplaceAll(line, " ", "")
			tape.instructions = append(tape.instructions, instruction)
		}
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo: %w", err)
	}
	
	return tape, nil
}

// ReadInstruction lê a próxima instrução da fita
func (t *Tape) ReadInstruction() (string, error) {
	if t.position >= len(t.instructions) {
		return "", fmt.Errorf("fim da fita alcançado")
	}
	
	instruction := t.instructions[t.position]
	t.position++
	return instruction, nil
}

// ReadData lê o próximo dado da fita
func (t *Tape) ReadData() (string, error) {
	if t.dataPosition >= len(t.data) {
		return "", fmt.Errorf("fim dos dados alcançado")
	}
	
	data := t.data[t.dataPosition]
	t.dataPosition++
	return data, nil
}

// Rewind rebobina a fita para o início
func (t *Tape) Rewind() {
	t.position = 0
	t.dataPosition = 0
}

// Seek move a posição de leitura para uma instrução específica
func (t *Tape) Seek(pos int) error {
	if pos < 0 || pos >= len(t.instructions) {
		return fmt.Errorf("posição inválida: %d (total: %d)", pos, len(t.instructions))
	}
	t.position = pos
	return nil
}

// GetPosition retorna a posição atual
func (t *Tape) GetPosition() int {
	return t.position
}

// Length retorna o número total de instruções
func (t *Tape) Length() int {
	return len(t.instructions)
}

// Dump retorna uma visualização da fita perfurada
func (t *Tape) Dump() string {
	result := "╔════════════════════════════════════════════════════════════════╗\n"
	result += "║              HARVARD MARK I - FITA PERFURADA                   ║\n"
	result += "╠════════════════════════════════════════════════════════════════╣\n"
	
	for i, inst := range t.instructions {
		marker := " "
		if i == t.position {
			marker = "►" // Indica posição atual
		}
		
		// Formata a instrução como XXXX YYYY ZZ
		formatted := inst
		if len(inst) == 10 {
			formatted = fmt.Sprintf("%s %s %s", inst[0:4], inst[4:8], inst[8:10])
		}
		
		result += fmt.Sprintf("║ %s %04d │ %s                                      ║\n", marker, i, formatted)
	}
	
	if len(t.data) > 0 {
		result += "╠════════════════════════════════════════════════════════════════╣\n"
		result += "║ DADOS:                                                         ║\n"
		for i, d := range t.data {
			marker := " "
			if i == t.dataPosition {
				marker = "►"
			}
			result += fmt.Sprintf("║ %s %04d │ %-50s ║\n", marker, i, d)
		}
	}
	
	result += "╚════════════════════════════════════════════════════════════════╝"
	return result
}

// VisualizeHoles cria uma visualização ASCII dos "furos" da fita
func (t *Tape) VisualizeHoles(instructionIndex int) string {
	if instructionIndex < 0 || instructionIndex >= len(t.instructions) {
		return "Instrução inválida"
	}
	
	inst := t.instructions[instructionIndex]
	if len(inst) != 10 {
		return "Formato de instrução inválido"
	}
	
	result := "┌──────────────────────────────────────────┐\n"
	result += "│  FITA PERFURADA - VISUALIZAÇÃO DE FUROS  │\n"
	result += "├──────────────────────────────────────────┤\n"
	
	// Cada dígito é representado por um padrão de furos
	for i, digit := range inst {
		holes := visualizeDigit(digit)
		label := ""
		if i < 4 {
			label = fmt.Sprintf("XXXX[%d]", i)
		} else if i < 8 {
			label = fmt.Sprintf("YYYY[%d]", i-4)
		} else {
			label = fmt.Sprintf("ZZ[%d]", i-8)
		}
		result += fmt.Sprintf("│ %s: %c │ %s │\n", label, digit, holes)
	}
	
	result += "└──────────────────────────────────────────┘"
	return result
}

// visualizeDigit cria uma representação visual de um dígito como furos
func visualizeDigit(digit rune) string {
	// Representação binária do dígito em "furos"
	d := int(digit - '0')
	holes := ""
	for i := 3; i >= 0; i-- {
		if d&(1<<uint(i)) != 0 {
			holes += "● "
		} else {
			holes += "○ "
		}
	}
	return holes
}
