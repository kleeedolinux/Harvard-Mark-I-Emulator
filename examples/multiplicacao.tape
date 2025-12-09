# PROGRAMA: Multiplicação Simples
# Descrição: Multiplica 12 × 5
# 
# Demonstra a operação de multiplicação do Mark I
# que levava cerca de 6 segundos na máquina real!

# Carregar 12 no registrador 0
0000 0012 21

# Carregar 5 no registrador 1
0001 0005 21

# Carregar reg[0] no acumulador
0000 0000 01

# Multiplicar pelo reg[1]
0000 0001 03

# Armazenar resultado no reg[2]
0002 0000 22

# Escrever resultado (deve ser 60)
0002 0000 41

# HALT
0000 0000 99
