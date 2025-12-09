# PROGRAMA: Teste de Salto Condicional
# Descrição: Demonstra saltos condicionais (JUMPZ, JUMPN, JUMPP)

# Carregar -5 no registrador 0
0000 0005 21

# Testar se negativo e saltar
0005 0000 32

# Esta instrução será pulada
0000 0999 21

# Carregar 0 no acumulador
0000 0000 21

# Testar se zero e saltar
0008 0000 31

# Esta instrução será pulada
0000 0888 21

# Carregar 42 no registrador 1
0001 0042 21

# Carregar no acumulador
0000 0001 01

# Testar se positivo e saltar
0013 0000 33

# Esta instrução será pulada
0000 0777 21

# Escrever sucesso
0001 0000 41

# HALT
0000 0000 99
