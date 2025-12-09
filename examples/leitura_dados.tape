# PROGRAMA: Leitura de Dados da Fita
# Descrição: Lê números da seção DATA e os processa

# Ler primeiro número para reg[0]
0000 0000 40

# Ler segundo número para reg[1]
0001 0000 40

# Somar os dois
0000 0000 01
0000 0001 01

# Armazenar resultado
0002 0000 22

# Escrever resultado
0002 0000 41

# HALT
0000 0000 99

# Seção de dados
DATA:
123
456
