# PROGRAMA: Sequência de Fibonacci
# Descrição: Calcula os primeiros números de Fibonacci
# 
# Registradores usados:
# [00] = F(n-2)
# [01] = F(n-1)
# [02] = F(n) atual
# [03] = contador
# [04] = limite (quantos números calcular)

# Inicializar F(0) = 0
0000 0000 21

# Inicializar F(1) = 1
0001 0001 21

# Carregar limite = 10
0004 0010 21

# Escrever F(0)
0000 0000 41

# Escrever F(1)
0001 0000 41

# LOOP: Calcular próximo Fibonacci
# Carregar F(n-1) no acumulador
0000 0001 01

# Adicionar F(n-2)
0000 0000 01

# Armazenar em F(n)
0002 0000 22

# Escrever F(n)
0002 0000 41

# Transferir F(n-1) para F(n-2)
0001 0000 20

# Transferir F(n) para F(n-1)
0002 0001 20

# Incrementar contador (simplificado - adiciona 1)
0003 0001 01
0003 0000 22

# Verificar se chegou ao limite (simplificado)
# Saltar para instrução 5 (loop)
0005 0000 30

# HALT
0000 0000 99
