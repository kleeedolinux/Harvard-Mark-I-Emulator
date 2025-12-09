# PROGRAMA: Divisão e Resto
# Descrição: Divide 100 por 7 e mostra resultado
# 
# Demonstra a operação de divisão decimal

# Carregar 100 no registrador 0
0000 0100 21

# Carregar 7 no registrador 1
0001 0007 21

# Carregar reg[0] no acumulador
0000 0000 01

# Dividir pelo reg[1]
0000 0001 04

# Armazenar quociente no reg[2]
0002 0000 22

# Escrever quociente
0002 0000 41

# HALT
0000 0000 99
