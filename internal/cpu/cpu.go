package cpu

import (
	"fmt"
	"math/rand"
	"time"
	
	"github.com/kleedolinux/harvardMARKi-emulator/internal/instruction"
	"github.com/kleedolinux/harvardMARKi-emulator/internal/memory"
	"github.com/kleedolinux/harvardMARKi-emulator/internal/tape"
)

// CPU representa o motor eletromecânico do Mark I
type CPU struct {
	store       *memory.Store
	tape        *tape.Tape
	accumulator *memory.Register // Registrador acumulador
	pc          int              // Program Counter (posição na fita)
	halted      bool
	
	// Configurações de simulação
	pedagogicalMode bool
	mechanicalDelay time.Duration
	randomFailures  bool
	
	// Estatísticas
	instructionsExecuted int
	totalDelay           time.Duration
	
	// Output
	output []string
}

// NewCPU cria uma nova CPU do Mark I
func NewCPU() *CPU {
	return &CPU{
		store:           memory.NewStore(),
		accumulator:     memory.NewRegister(),
		pc:              0,
		halted:          false,
		pedagogicalMode: false,
		mechanicalDelay: 500 * time.Millisecond, // Simulação de 0.5s por operação
		randomFailures:  false,
		output:          make([]string, 0),
	}
}

// LoadTape carrega uma fita na CPU
func (c *CPU) LoadTape(t *tape.Tape) {
	c.tape = t
	c.pc = 0
	c.halted = false
}

// SetPedagogicalMode ativa/desativa o modo pedagógico
func (c *CPU) SetPedagogicalMode(enabled bool) {
	c.pedagogicalMode = enabled
}

// SetMechanicalDelay define o atraso mecânico simulado
func (c *CPU) SetMechanicalDelay(delay time.Duration) {
	c.mechanicalDelay = delay
}

// SetRandomFailures ativa/desativa falhas mecânicas aleatórias
func (c *CPU) SetRandomFailures(enabled bool) {
	c.randomFailures = enabled
}

// Step executa uma única instrução
func (c *CPU) Step() error {
	if c.halted {
		return fmt.Errorf("CPU está parada (HALT)")
	}
	
	if c.tape == nil {
		return fmt.Errorf("nenhuma fita carregada")
	}
	
	// Simula falha mecânica aleatória
	if c.randomFailures && rand.Float64() < 0.05 { // 5% de chance
		failures := []string{
			"FALHA MECÂNICA: Correia de transmissão escorregou!",
			"FALHA MECÂNICA: Relé travado detectado!",
			"FALHA MECÂNICA: Engrenagem desalinhada!",
			"FALHA MECÂNICA: Fita perfurada rasgou levemente!",
			"FALHA MECÂNICA: Eixo giratório com atrito excessivo!",
		}
		return fmt.Errorf(failures[rand.Intn(len(failures))])
	}
	
	// Lê a instrução da fita
	instStr, err := c.tape.ReadInstruction()
	if err != nil {
		c.halted = true
		return fmt.Errorf("fim do programa: %w", err)
	}
	
	// Parse da instrução
	inst, err := instruction.Parse(instStr)
	if err != nil {
		return fmt.Errorf("erro ao decodificar instrução '%s': %w", instStr, err)
	}
	
	// Modo pedagógico: explica a instrução
	if c.pedagogicalMode {
		fmt.Println("\n" + inst.Explain())
		fmt.Printf("\nExecutando... (atraso mecânico: %v)\n", c.mechanicalDelay)
	}
	
	// Simula atraso mecânico
	time.Sleep(c.mechanicalDelay)
	c.totalDelay += c.mechanicalDelay
	
	// Executa a instrução
	if err := c.execute(inst); err != nil {
		return fmt.Errorf("erro ao executar instrução %s: %w", inst.StringFormatted(), err)
	}
	
	c.instructionsExecuted++
	
	// Modo pedagógico: mostra estado após execução
	if c.pedagogicalMode {
		fmt.Printf("\nEstado após execução:\n")
		fmt.Printf("   Acumulador: %s\n", c.accumulator.String())
		fmt.Printf("   PC: %d\n", c.pc)
	}
	
	return nil
}

// execute executa uma instrução específica
func (c *CPU) execute(inst *instruction.Instruction) error {
	switch inst.OpCode {
	case instruction.OpAdd:
		return c.opAdd(inst)
	case instruction.OpSub:
		return c.opSub(inst)
	case instruction.OpMul:
		return c.opMul(inst)
	case instruction.OpDiv:
		return c.opDiv(inst)
	case instruction.OpTransfer:
		return c.opTransfer(inst)
	case instruction.OpLoad:
		return c.opLoad(inst)
	case instruction.OpStore:
		return c.opStore(inst)
	case instruction.OpJump:
		return c.opJump(inst)
	case instruction.OpJumpZero:
		return c.opJumpZero(inst)
	case instruction.OpJumpNeg:
		return c.opJumpNeg(inst)
	case instruction.OpJumpPos:
		return c.opJumpPos(inst)
	case instruction.OpRead:
		return c.opRead(inst)
	case instruction.OpWrite:
		return c.opWrite(inst)
	case instruction.OpHalt:
		return c.opHalt(inst)
	case instruction.OpNop:
		return nil // Não faz nada
	default:
		return fmt.Errorf("opcode não implementado: %02d", inst.OpCode)
	}
}

// Operações aritméticas
func (c *CPU) opAdd(inst *instruction.Instruction) error {
	// Converte Addr2 para endereço de memória (0-71)
	addr := inst.Addr2 % 72
	reg, err := c.store.Get(addr)
	if err != nil {
		return err
	}
	c.accumulator.Add(reg)
	return nil
}

func (c *CPU) opSub(inst *instruction.Instruction) error {
	addr := inst.Addr2 % 72
	reg, err := c.store.Get(addr)
	if err != nil {
		return err
	}
	c.accumulator.Sub(reg)
	return nil
}

func (c *CPU) opMul(inst *instruction.Instruction) error {
	addr := inst.Addr2 % 72
	reg, err := c.store.Get(addr)
	if err != nil {
		return err
	}
	c.accumulator.Mul(reg)
	return nil
}

func (c *CPU) opDiv(inst *instruction.Instruction) error {
	addr := inst.Addr2 % 72
	reg, err := c.store.Get(addr)
	if err != nil {
		return err
	}
	return c.accumulator.Div(reg)
}

// Operações de transferência
func (c *CPU) opTransfer(inst *instruction.Instruction) error {
	addr1 := inst.Addr1 % 72
	addr2 := inst.Addr2 % 72
	
	src, err := c.store.Get(addr1)
	if err != nil {
		return err
	}
	
	return c.store.Set(addr2, src)
}

func (c *CPU) opLoad(inst *instruction.Instruction) error {
	addr := inst.Addr1 % 72
	
	// Cria um registrador com o valor de Addr2
	reg, err := memory.NewRegisterFromString(fmt.Sprintf("%d", inst.Addr2))
	if err != nil {
		return err
	}
	
	return c.store.Set(addr, reg)
}

func (c *CPU) opStore(inst *instruction.Instruction) error {
	addr := inst.Addr1 % 72
	return c.store.Set(addr, c.accumulator)
}

// Operações de controle de fluxo
func (c *CPU) opJump(inst *instruction.Instruction) error {
	return c.tape.Seek(inst.Addr1)
}

func (c *CPU) opJumpZero(inst *instruction.Instruction) error {
	if c.accumulator.IsZero() {
		return c.tape.Seek(inst.Addr1)
	}
	return nil
}

func (c *CPU) opJumpNeg(inst *instruction.Instruction) error {
	if c.accumulator.IsNegative() {
		return c.tape.Seek(inst.Addr1)
	}
	return nil
}

func (c *CPU) opJumpPos(inst *instruction.Instruction) error {
	if !c.accumulator.IsNegative() && !c.accumulator.IsZero() {
		return c.tape.Seek(inst.Addr1)
	}
	return nil
}

// Operações de I/O
func (c *CPU) opRead(inst *instruction.Instruction) error {
	addr := inst.Addr1 % 72
	
	data, err := c.tape.ReadData()
	if err != nil {
		return err
	}
	
	reg, err := memory.NewRegisterFromString(data)
	if err != nil {
		return fmt.Errorf("dado inválido na fita: %s", data)
	}
	
	return c.store.Set(addr, reg)
}

func (c *CPU) opWrite(inst *instruction.Instruction) error {
	addr := inst.Addr1 % 72
	reg, err := c.store.Get(addr)
	if err != nil {
		return err
	}
	
	output := fmt.Sprintf("[OUTPUT] %s", reg.String())
	c.output = append(c.output, output)
	fmt.Println(output)
	return nil
}

func (c *CPU) opHalt(inst *instruction.Instruction) error {
	c.halted = true
	return nil
}

// Run executa o programa até o HALT ou erro
func (c *CPU) Run() error {
	for !c.halted {
		if err := c.Step(); err != nil {
			if c.halted {
				return nil // HALT normal
			}
			return err
		}
	}
	return nil
}

// GetStore retorna a memória
func (c *CPU) GetStore() *memory.Store {
	return c.store
}

// GetAccumulator retorna o acumulador
func (c *CPU) GetAccumulator() *memory.Register {
	return c.accumulator
}

// GetOutput retorna todas as saídas
func (c *CPU) GetOutput() []string {
	return c.output
}

// GetStats retorna estatísticas de execução
func (c *CPU) GetStats() string {
	return fmt.Sprintf(`
╔════════════════════════════════════════════════════════════════╗
║              ESTATÍSTICAS DE EXECUÇÃO                          ║
╠════════════════════════════════════════════════════════════════╣
║ Instruções executadas: %-39d ║
║ Tempo total simulado:  %-39v ║
║ Tempo médio/instrução: %-39v ║
╚════════════════════════════════════════════════════════════════╝`,
		c.instructionsExecuted,
		c.totalDelay,
		c.totalDelay/time.Duration(max(c.instructionsExecuted, 1)),
	)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
