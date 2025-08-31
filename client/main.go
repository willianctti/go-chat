package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	servidor := "localhost:8080"
	
	// conectar ao servidor
	conn, err := net.Dial("tcp", servidor)
	if err != nil {
		log.Fatalf("Erro ao conectar ao servidor: %v", err)
	}
	defer conn.Close()
	
	fmt.Println("Conectado ao servidor de chat!")
	fmt.Println("Digite suas mensagens (Ctrl+C para sair):")
	
	// canal para sincronizar goroutines
	done := make(chan bool)
	
	// goroutine para receber mensagens do servidor
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			mensagem := scanner.Text()
			fmt.Println(mensagem)
		}
		if err := scanner.Err(); err != nil {
			log.Printf("erro ao ler mensagem do servidor: %v", err)
		}
		done <- true
	}()
	
	//  enviar mensagens para o servidor
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			mensagem := scanner.Text()
			
			_, err := fmt.Fprintln(conn, mensagem)
			if err != nil {
				log.Printf("Erro ao enviar mensagem: %v", err)
				break
			}
			
			// Se o usuário digitou /quit, sair
			if strings.TrimSpace(mensagem) == "/quit" {
				break
			}
		}
		if err := scanner.Err(); err != nil {
			log.Printf("Erro ao ler entrada do usuário: %v", err)
		}
		done <- true
	}()
	
	// agurrdar uma das goroutines terminar
	<-done
	fmt.Println("Desconectado do servidor.")
} 