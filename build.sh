#!/bin/bash

echo "Compilando o sistema de chat..."

# Compilar servidor
echo "Compilando servidor..."
cd server
go build -o servidor main.go
if [ $? -eq 0 ]; then
    echo "Servidor compilado com sucesso!"
else
    echo "Erro ao compilar servidor"
    exit 1
fi
cd ..

# Compilar cliente
echo "Compilando cliente..."
cd client
go build -o cliente main.go
if [ $? -eq 0 ]; then
    echo "Cliente compilado com sucesso!"
else
    echo "Erro ao compilar cliente"
    exit 1
fi
cd ..

echo ""
echo "Compilação concluída!"
echo ""
echo "Para executar o servidor:"
echo "  cd server && ./servidor"
echo ""
echo "Para executar o cliente:"
echo "  cd client && ./cliente"
echo ""
echo "Ou use 'go run' diretamente:"
echo "  go run server/main.go  # Para o servidor"
echo "  go run client/main.go  # Para o cliente" 