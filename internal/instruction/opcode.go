package instruction

import "fmt"

// OpCode representa os códigos de operação do Mark I (todos numéricos!)
type OpCode int

const (
	// Operações aritméticas básicas
	OpAdd OpCode = 01 // Adição (~0.3s)
	OpSub OpCode = 02 // Subtração (~0.3s)
	OpMul OpCode = 03 // Multiplicação (~6s)
	OpDiv OpCode = 04 // Divisão (~15.3s)
	
	// Operações aritméticas avançadas
	OpAbs      OpCode = 05 // Valor absoluto
	OpNegate   OpCode = 06 // Negação (troca de sinal)
	OpSquare   OpCode = 07 // Quadrado
	OpSqrt     OpCode = 8 // Raiz quadrada
	OpRecip    OpCode = 9 // Recíproco (1/x)
	
	// Funções transcendentais (muito lentas no Mark I real!)
	OpLog      OpCode = 10 // Logaritmo natural (~60s)
	OpLog10    OpCode = 11 // Logaritmo base 10 (~60s)
	OpExp      OpCode = 12 // Exponencial e^x (~60s)
	OpPower    OpCode = 13 // Potência x^y
	
	// Funções trigonométricas (~60s cada)
	OpSin      OpCode = 14 // Seno
	OpCos      OpCode = 15 // Cosseno
	OpTan      OpCode = 16 // Tangente
	OpArcsin   OpCode = 17 // Arco seno
	OpArccos   OpCode = 18 // Arco cosseno
	OpArctan   OpCode = 19 // Arco tangente
	
	// Operações de transferência
	OpTransfer OpCode = 20 // Transferência de dados
	OpLoad     OpCode = 21 // Carregar constante
	OpStore    OpCode = 22 // Armazenar resultado
	OpCopy     OpCode = 23 // Copiar registrador
	OpSwap     OpCode = 24 // Trocar dois registradores
	OpClear    OpCode = 25 // Limpar registrador
	
	// Operações de controle de fluxo
	OpJump     OpCode = 30 // Salto incondicional
	OpJumpZero OpCode = 31 // Salto se zero
	OpJumpNeg  OpCode = 32 // Salto se negativo
	OpJumpPos  OpCode = 33 // Salto se positivo
	OpJumpNZ   OpCode = 34 // Salto se não-zero
	OpCall     OpCode = 35 // Chamada de sub-rotina (simulada)
	OpReturn   OpCode = 36 // Retorno de sub-rotina (simulada)
	
	// Operações de I/O
	OpRead     OpCode = 40 // Ler da fita de dados
	OpWrite    OpCode = 41 // Escrever (imprimir)
	OpReadCard OpCode = 42 // Ler de cartão perfurado (simulado)
	OpPunch    OpCode = 43 // Perfurar saída (simulado)
	OpPrint    OpCode = 44 // Imprimir formatado
	
	// Operações de comparação
	OpCompare  OpCode = 50 // Comparar dois valores
	OpMax      OpCode = 51 // Máximo de dois valores
	OpMin      OpCode = 52 // Mínimo de dois valores
	
	// Operações de controle de máquina
	OpStop     OpCode = 98 // Parar e aguardar intervenção
	OpHalt     OpCode = 99 // Parar execução
	OpNop      OpCode = 00 // Nenhuma operação
)

// String retorna o nome da operação (para modo pedagógico)
func (op OpCode) String() string {
	switch op {
	// Aritméticas básicas
	case OpAdd:
		return "ADD (Adição)"
	case OpSub:
		return "SUB (Subtração)"
	case OpMul:
		return "MUL (Multiplicação)"
	case OpDiv:
		return "DIV (Divisão)"
	
	// Aritméticas avançadas
	case OpAbs:
		return "ABS (Valor Absoluto)"
	case OpNegate:
		return "NEG (Negação)"
	case OpSquare:
		return "SQR (Quadrado)"
	case OpSqrt:
		return "SQRT (Raiz Quadrada)"
	case OpRecip:
		return "RECIP (Recíproco)"
	
	// Transcendentais
	case OpLog:
		return "LOG (Logaritmo Natural)"
	case OpLog10:
		return "LOG10 (Logaritmo Base 10)"
	case OpExp:
		return "EXP (Exponencial)"
	case OpPower:
		return "POW (Potência)"
	
	// Trigonométricas
	case OpSin:
		return "SIN (Seno)"
	case OpCos:
		return "COS (Cosseno)"
	case OpTan:
		return "TAN (Tangente)"
	case OpArcsin:
		return "ASIN (Arco Seno)"
	case OpArccos:
		return "ACOS (Arco Cosseno)"
	case OpArctan:
		return "ATAN (Arco Tangente)"
	
	// Transferência
	case OpTransfer:
		return "TRANSFER (Transferência)"
	case OpLoad:
		return "LOAD (Carregar)"
	case OpStore:
		return "STORE (Armazenar)"
	case OpCopy:
		return "COPY (Copiar)"
	case OpSwap:
		return "SWAP (Trocar)"
	case OpClear:
		return "CLEAR (Limpar)"
	
	// Controle de fluxo
	case OpJump:
		return "JUMP (Salto)"
	case OpJumpZero:
		return "JUMPZ (Salto se Zero)"
	case OpJumpNeg:
		return "JUMPN (Salto se Negativo)"
	case OpJumpPos:
		return "JUMPP (Salto se Positivo)"
	case OpJumpNZ:
		return "JUMPNZ (Salto se Não-Zero)"
	case OpCall:
		return "CALL (Chamar Sub-rotina)"
	case OpReturn:
		return "RET (Retornar)"
	
	// I/O
	case OpRead:
		return "READ (Ler)"
	case OpWrite:
		return "WRITE (Escrever)"
	case OpReadCard:
		return "READCARD (Ler Cartão)"
	case OpPunch:
		return "PUNCH (Perfurar)"
	case OpPrint:
		return "PRINT (Imprimir)"
	
	// Comparação
	case OpCompare:
		return "CMP (Comparar)"
	case OpMax:
		return "MAX (Máximo)"
	case OpMin:
		return "MIN (Mínimo)"
	
	// Controle
	case OpStop:
		return "STOP (Parar)"
	case OpHalt:
		return "HALT (Parar)"
	case OpNop:
		return "NOP (Nenhuma Operação)"
	default:
		return fmt.Sprintf("UNKNOWN (%02d)", op)
	}
}

// Description retorna uma descrição detalhada (modo pedagógico)
func (op OpCode) Description() string {
	switch op {
	// Aritméticas básicas
	case OpAdd:
		return "Soma o valor do endereço YYYY ao acumulador"
	case OpSub:
		return "Subtrai o valor do endereço YYYY do acumulador"
	case OpMul:
		return "Multiplica o acumulador pelo valor do endereço YYYY"
	case OpDiv:
		return "Divide o acumulador pelo valor do endereço YYYY"
	
	// Aritméticas avançadas
	case OpAbs:
		return "Calcula o valor absoluto do acumulador"
	case OpNegate:
		return "Inverte o sinal do acumulador"
	case OpSquare:
		return "Eleva o acumulador ao quadrado"
	case OpSqrt:
		return "Calcula a raiz quadrada do acumulador"
	case OpRecip:
		return "Calcula o recíproco (1/x) do acumulador"
	
	// Transcendentais
	case OpLog:
		return "Calcula o logaritmo natural do acumulador"
	case OpLog10:
		return "Calcula o logaritmo base 10 do acumulador"
	case OpExp:
		return "Calcula e^(acumulador)"
	case OpPower:
		return "Eleva o acumulador à potência do valor em YYYY"
	
	// Trigonométricas
	case OpSin:
		return "Calcula o seno do acumulador (em radianos)"
	case OpCos:
		return "Calcula o cosseno do acumulador (em radianos)"
	case OpTan:
		return "Calcula a tangente do acumulador (em radianos)"
	case OpArcsin:
		return "Calcula o arco seno do acumulador"
	case OpArccos:
		return "Calcula o arco cosseno do acumulador"
	case OpArctan:
		return "Calcula o arco tangente do acumulador"
	
	// Transferência
	case OpTransfer:
		return "Transfere dados do endereço XXXX para YYYY"
	case OpLoad:
		return "Carrega a constante YYYY no endereço XXXX"
	case OpStore:
		return "Armazena o acumulador no endereço XXXX"
	case OpCopy:
		return "Copia o valor de XXXX para YYYY"
	case OpSwap:
		return "Troca os valores dos endereços XXXX e YYYY"
	case OpClear:
		return "Limpa (zera) o registrador no endereço XXXX"
	
	// Controle de fluxo
	case OpJump:
		return "Salta para a instrução no endereço XXXX"
	case OpJumpZero:
		return "Salta para XXXX se o acumulador for zero"
	case OpJumpNeg:
		return "Salta para XXXX se o acumulador for negativo"
	case OpJumpPos:
		return "Salta para XXXX se o acumulador for positivo"
	case OpJumpNZ:
		return "Salta para XXXX se o acumulador não for zero"
	case OpCall:
		return "Chama sub-rotina no endereço XXXX"
	case OpReturn:
		return "Retorna de sub-rotina"
	
	// I/O
	case OpRead:
		return "Lê o próximo valor da fita para o endereço XXXX"
	case OpWrite:
		return "Escreve o valor do endereço XXXX na saída"
	case OpReadCard:
		return "Lê um cartão perfurado para o endereço XXXX"
	case OpPunch:
		return "Perfura o valor do endereço XXXX em cartão"
	case OpPrint:
		return "Imprime o valor do endereço XXXX formatado"
	
	// Comparação
	case OpCompare:
		return "Compara acumulador com o valor em YYYY"
	case OpMax:
		return "Armazena o máximo entre acumulador e YYYY"
	case OpMin:
		return "Armazena o mínimo entre acumulador e YYYY"
	
	// Controle
	case OpStop:
		return "Para e aguarda intervenção do operador"
	case OpHalt:
		return "Para a execução do programa"
	case OpNop:
		return "Não faz nada (gasta tempo mecânico)"
	default:
		return "Operação desconhecida"
	}
}

// IsValid verifica se o opcode é válido
func (op OpCode) IsValid() bool {
	validOps := []OpCode{
		// Aritméticas
		OpAdd, OpSub, OpMul, OpDiv,
		OpAbs, OpNegate, OpSquare, OpSqrt, OpRecip,
		// Transcendentais
		OpLog, OpLog10, OpExp, OpPower,
		// Trigonométricas
		OpSin, OpCos, OpTan, OpArcsin, OpArccos, OpArctan,
		// Transferência
		OpTransfer, OpLoad, OpStore, OpCopy, OpSwap, OpClear,
		// Controle de fluxo
		OpJump, OpJumpZero, OpJumpNeg, OpJumpPos, OpJumpNZ, OpCall, OpReturn,
		// I/O
		OpRead, OpWrite, OpReadCard, OpPunch, OpPrint,
		// Comparação
		OpCompare, OpMax, OpMin,
		// Controle
		OpStop, OpHalt, OpNop,
	}
	
	for _, valid := range validOps {
		if op == valid {
			return true
		}
	}
	return false
}
