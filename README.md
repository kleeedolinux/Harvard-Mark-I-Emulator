# Harvard Mark I Emulator

**O Bêbado Mecânico Gigante (1944)**

Um emulador completo do Harvard Mark I escrito em Go, simulando a primeira máquina de computação automática eletromecânica em larga escala.

```
╔════════════════════════════════════════════════════════════════╗
║   ██╗  ██╗ █████╗ ██████╗ ██╗   ██╗ █████╗ ██████╗ ██████╗    ║
║   ██║  ██║██╔══██╗██╔══██╗██║   ██║██╔══██╗██╔══██╗██╔══██╗   ║
║   ███████║███████║██████╔╝██║   ██║███████║██████╔╝██║  ██║   ║
║   ██╔══██║██╔══██║██╔══██╗╚██╗ ██╔╝██╔══██║██╔══██╗██║  ██║   ║
║   ██║  ██║██║  ██║██║  ██║ ╚████╔╝ ██║  ██║██║  ██║██████╔╝   ║
║   ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝  ╚═══╝  ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝    ║
╚════════════════════════════════════════════════════════════════╝
```

## Características

### Autenticidade Histórica
- **100% Numérico** - Sem mnemonics, sem assembly, apenas códigos decimais
- **Aritmética Decimal** - Operações em decimal puro, não binário
- **72 Registradores** - Cada um com 23 dígitos decimais
- **Fita Perfurada** - Sistema de entrada via fita simulada
- **Atrasos Mecânicos** - Simula os 0.3-1.0 segundos por operação
- **Instruções de 10 Dígitos** - Formato XXXXYYYYYYZZ

### Características do Emulador
- **Modo Pedagógico** - Explica cada instrução em detalhes
- **Modo Raiz** - Experiência crua, apenas números
- **Velocidade Ajustável** - Configure o atraso mecânico
- **Modo Caos** - Falhas mecânicas aleatórias simuladas
- **Visualizações** - Dump de memória, fita perfurada, estatísticas

## Arquitetura do Mark I

### Especificações da Máquina Real
- **Tamanho**: 15 metros de comprimento, 2.4 metros de altura
- **Peso**: 4.500 kg
- **Componentes**: 760.000 partes móveis
- **Cabeamento**: 500 milhas (800 km) de fios
- **Velocidade**: 
  - Adição/Subtração: ~0.3 segundos
  - Multiplicação: ~6 segundos
  - Divisão: ~15 segundos
- **Memória**: 72 registradores de 23 dígitos decimais

### Formato de Instrução

```
XXXX YYYY ZZ
│    │    └─ OpCode (2 dígitos)
│    └────── Endereço 2 ou Constante (4 dígitos)
└─────────── Endereço 1 (4 dígitos)
```

### Códigos de Operação (OpCodes)

| Código | Operação | Descrição |
|--------|----------|-----------|
| `01` | ADD | Adição |
| `02` | SUB | Subtração |
| `03` | MUL | Multiplicação |
| `04` | DIV | Divisão |
| `20` | TRANSFER | Transferência de dados |
| `21` | LOAD | Carregar constante |
| `22` | STORE | Armazenar resultado |
| `30` | JUMP | Salto incondicional |
| `31` | JUMPZ | Salto se zero |
| `32` | JUMPN | Salto se negativo |
| `33` | JUMPP | Salto se positivo |
| `40` | READ | Ler da fita |
| `41` | WRITE | Escrever (imprimir) |
| `99` | HALT | Parar execução |
| `00` | NOP | Nenhuma operação |

**Nota:** Consulte `PROGRAMMING_MANUAL.md` para a lista completa de todos os 50+ opcodes históricos.

## Instalação

### Pré-requisitos
- Go 1.21 ou superior

### Compilar
```bash
cd harvardMARKi-emulator
go build -o marki cmd/marki/main.go
```

### Executar
```bash
./marki
```

## Uso

### Comandos Disponíveis

#### Fita Perfurada
- `load <arquivo>` - Carrega uma fita perfurada
- `tape` - Mostra o conteúdo da fita

#### Execução
- `run` - Executa o programa até HALT
- `step` - Executa uma única instrução
- `reset` - Reinicia a CPU e rebobina a fita

#### Inspeção
- `dump [ini fim]` - Mostra memória (padrão: todos os 72 registradores)
- `acc` - Mostra o acumulador
- `stats` - Mostra estatísticas de execução

#### Configuração
- `pedagogical` - Alterna modo pedagógico (explicações detalhadas)
- `speed <ms>` - Define atraso mecânico em milissegundos
- `chaos` - Alterna falhas mecânicas aleatórias

#### Outros
- `examples` - Lista programas de exemplo
- `help` - Mostra ajuda
- `quit` - Sai do emulador

## Programando o Mark I

### Exemplo 1: Soma Simples

```
# Carregar 100 no registrador 0
0000 0100 21

# Carregar 250 no registrador 1
0001 0250 21

# Adicionar reg[1] ao acumulador
0000 0001 01

# Adicionar reg[0] ao acumulador
0000 0000 01

# Armazenar resultado no registrador 2
0002 0000 22

# Escrever resultado
0002 0000 41

# HALT
0000 0000 99
```

### Exemplo 2: Multiplicação

```
# Carregar 12 no registrador 0
0000 0012 21

# Carregar 5 no registrador 1
0001 0005 21

# Carregar reg[0] no acumulador
0000 0000 01

# Multiplicar pelo reg[1]
0000 0001 03

# Armazenar resultado
0002 0000 22

# Escrever resultado (60)
0002 0000 41

# HALT
0000 0000 99
```

### Exemplo 3: Leitura de Dados

```
# Ler primeiro número
0000 0000 40

# Ler segundo número
0001 0000 40

# Somar
0000 0000 01
0000 0001 01

# Escrever resultado
0002 0000 41

# HALT
0000 0000 99

# Seção de dados
DATA:
123
456
```

## Modo Pedagógico

Quando ativado, o modo pedagógico mostra:

```
╔════════════════════════════════════════════════════════════════╗
║ INSTRUÇÃO: 0000 0100 21                                        ║
╠════════════════════════════════════════════════════════════════╣
║ Endereço 1 (XXXX): 0000                                       ║
║ Endereço 2 (YYYY): 0100                                       ║
║ OpCode (ZZ):       21                                         ║
╠════════════════════════════════════════════════════════════════╣
║ Operação: LOAD (Carregar)                                     ║
║                                                                ║
║ Carrega a constante YYYY no endereço XXXX                     ║
╚════════════════════════════════════════════════════════════════╝

Executando... (atraso mecânico: 500ms)

Estado após execução:
   Acumulador: +00000000000000000000000
   PC: 1
```

## Sessão de Exemplo

```bash
$ ./marki

MARK-I> load examples/soma.tape
Fita carregada: examples/soma.tape (7 instruções)

MARK-I> pedagogical
Modo pedagógico alternado

MARK-I> speed 100
Atraso mecânico definido para 100ms

MARK-I> run
Iniciando execução do programa...
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

[OUTPUT] +00000000000000000000350

Programa finalizado com sucesso!

Tempo real de execução: 723ms

╔════════════════════════════════════════════════════════════════╗
║              ESTATÍSTICAS DE EXECUÇÃO                          ║
╠════════════════════════════════════════════════════════════════╣
║ Instruções executadas: 7                                       ║
║ Tempo total simulado:  700ms                                   ║
║ Tempo médio/instrução: 100ms                                   ║
╚════════════════════════════════════════════════════════════════╝

MARK-I> dump 0 2
╔══════════════════════════════════════════════════════╗
║      REGISTERS 00-02                                 ║
╠══════════════════════════════════════════════════════╣
║ [00] +00000000000000000000100 ║
║ [01] +00000000000000000000250 ║
║ [02] +00000000000000000000350 ║
╚══════════════════════════════════════════════════════╝

MARK-I> quit
Desligando o Mark I... Até logo!
```

## Modo Caos

Ative o modo caos para experimentar falhas mecânicas aleatórias:

```
MARK-I> chaos
Modo CAOS ativado! Prepare-se para falhas mecânicas aleatórias!

MARK-I> run
FALHA MECÂNICA: Correia de transmissão escorregou!
FALHA MECÂNICA: Relé travado detectado!
FALHA MECÂNICA: Engrenagem desalinhada!
```

## Programas de Exemplo

O emulador vem com vários programas de exemplo:

- `examples/soma.tape` - Soma simples
- `examples/fibonacci.tape` - Sequência de Fibonacci
- `examples/multiplicacao.tape` - Multiplicação
- `examples/divisao.tape` - Divisão
- `examples/saltos.tape` - Saltos condicionais
- `examples/leitura_dados.tape` - Leitura de dados da fita

## História

O Harvard Mark I (oficialmente IBM Automatic Sequence Controlled Calculator) foi concluído em 1944 na Universidade de Harvard. Foi uma das primeiras máquinas de computação automática em larga escala.

### Curiosidades
- Grace Hopper foi uma das primeiras programadoras do Mark I
- A máquina operava 24 horas por dia durante a Segunda Guerra Mundial
- Foi usada para cálculos balísticos e de projeto do Projeto Manhattan
- O termo "bug" de computador originou-se quando uma mariposa foi encontrada em um relé do Mark II

## Estrutura do Projeto

```
harvardMARKi-emulator/
├── cmd/
│   └── marki/          # Executável principal
│       └── main.go
├── internal/
│   ├── cpu/            # Motor do Mark I
│   │   └── cpu.go
│   ├── memory/         # Sistema de memória
│   │   ├── register.go
│   │   └── store.go
│   ├── instruction/    # Decodificador de instruções
│   │   ├── opcode.go
│   │   └── instruction.go
│   └── tape/           # Sistema de fita perfurada
│       └── tape.go
├── examples/           # Programas de exemplo
│   ├── soma.tape
│   ├── fibonacci.tape
│   ├── multiplicacao.tape
│   ├── divisao.tape
│   ├── saltos.tape
│   └── leitura_dados.tape
├── go.mod
├── README.md
└── PROGRAMMING_MANUAL.md  # Manual completo de programação
```

## Contribuindo

Contribuições são bem-vindas! Sinta-se à vontade para:
- Adicionar novos programas de exemplo
- Melhorar a documentação
- Corrigir bugs
- Adicionar novos recursos

## Licença

Este projeto é de código aberto e está disponível sob a licença MIT.


