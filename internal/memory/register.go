package memory

import (
	"fmt"
	"math/big"
	"strings"
)

// Register representa um registrador decimal de 23 dígitos do Mark I
// O Mark I operava em decimal puro, não binário!
type Register struct {
	value *big.Int // Armazena até 23 dígitos decimais
	sign  bool     // true = positivo, false = negativo
}

const MaxDigits = 23

// NewRegister cria um novo registrador zerado
func NewRegister() *Register {
	return &Register{
		value: big.NewInt(0),
		sign:  true,
	}
}

// NewRegisterFromString cria um registrador a partir de uma string decimal
func NewRegisterFromString(s string) (*Register, error) {
	s = strings.TrimSpace(s)
	sign := true
	
	if strings.HasPrefix(s, "-") {
		sign = false
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	
	// Preenche com zeros à esquerda até 23 dígitos
	if len(s) < MaxDigits {
		s = strings.Repeat("0", MaxDigits-len(s)) + s
	} else if len(s) > MaxDigits {
		return nil, fmt.Errorf("número excede %d dígitos: %s", MaxDigits, s)
	}
	
	val := new(big.Int)
	_, ok := val.SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("valor decimal inválido: %s", s)
	}
	
	return &Register{
		value: val,
		sign:  sign,
	}, nil
}

// Set define o valor do registrador
func (r *Register) Set(other *Register) {
	r.value.Set(other.value)
	r.sign = other.sign
}

// Add adiciona outro registrador (operação decimal!)
func (r *Register) Add(other *Register) {
	if r.sign == other.sign {
		r.value.Add(r.value, other.value)
	} else {
		cmp := r.value.Cmp(other.value)
		if cmp >= 0 {
			r.value.Sub(r.value, other.value)
		} else {
			r.value.Sub(other.value, r.value)
			r.sign = other.sign
		}
	}
	r.normalize()
}

// Sub subtrai outro registrador
func (r *Register) Sub(other *Register) {
	negated := &Register{
		value: new(big.Int).Set(other.value),
		sign:  !other.sign,
	}
	r.Add(negated)
}

// Mul multiplica por outro registrador
func (r *Register) Mul(other *Register) {
	r.value.Mul(r.value, other.value)
	r.sign = r.sign == other.sign
	r.normalize()
}

// Div divide por outro registrador
func (r *Register) Div(other *Register) error {
	if other.value.Sign() == 0 {
		return fmt.Errorf("divisão por zero")
	}
	r.value.Div(r.value, other.value)
	r.sign = r.sign == other.sign
	r.normalize()
	return nil
}

// normalize garante que o valor não exceda 23 dígitos
func (r *Register) normalize() {
	maxVal := new(big.Int)
	maxVal.SetString(strings.Repeat("9", MaxDigits), 10)
	
	if r.value.Cmp(maxVal) > 0 {
		r.value.Mod(r.value, maxVal)
	}
	
	if r.value.Sign() == 0 {
		r.sign = true
	}
}

// String retorna a representação em string (23 dígitos)
func (r *Register) String() string {
	s := r.value.String()
	// Preenche com zeros à esquerda
	if len(s) < MaxDigits {
		s = strings.Repeat("0", MaxDigits-len(s)) + s
	}
	if !r.sign {
		return "-" + s
	}
	return "+" + s
}

// IsZero verifica se o registrador é zero
func (r *Register) IsZero() bool {
	return r.value.Sign() == 0
}

// IsNegative verifica se o registrador é negativo
func (r *Register) IsNegative() bool {
	return !r.sign && r.value.Sign() != 0
}
