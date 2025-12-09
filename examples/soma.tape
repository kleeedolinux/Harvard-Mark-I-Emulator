# PROGRAMA: Soma Simples
# Descrição: Soma dois números e armazena o resultado
# Autor: Harvard Mark I Emulator
# 
# Este programa demonstra operações básicas:
# 1. Carrega dois números na memória
# 2. Soma-os
# 3. Armazena o resultado
# 4. Imprime o resultado

# Formato: XXXX YYYY ZZ
# XXXX = endereço 1
# YYYY = endereço 2 ou constante
# ZZ = opcode

# Carregar 100 no registrador 0
0000 0100 21

# Carregar 250 no registrador 1
0001 0250 21

# Adicionar reg[1] ao acumulador (inicialmente 0)
0000 0001 01

# Adicionar reg[0] ao acumulador
0000 0000 01

# Armazenar resultado no registrador 2
0002 0000 22

# Escrever resultado
0002 0000 41

# HALT
0000 0000 99
