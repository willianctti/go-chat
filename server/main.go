package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

type Cliente struct {
	conn     net.Conn //essa é a conexão tcp ativa com o cliente
	nickname string
}

type Servidor struct {
	clientes map[net.Conn]*Cliente //um mapa que associa cada conexão TCP a um cliente
	mutex    sync.RWMutex //garante que apenas uma goroutine por vez acesse os dados
} 

// cria uma nova instância do servidor (mapa inicialmente vazio)
func NovoServidor() *Servidor {
	return &Servidor{
		clientes: make(map[net.Conn]*Cliente),
	}
}

// adiciona um novo cliente ao servidor
func (s *Servidor) AdicionarCliente(conn net.Conn) *Cliente {
	cliente := &Cliente{
		conn:     conn,
		nickname: fmt.Sprintf("Usuario%d", len(s.clientes)+1),
	}
	
	//Lock: Bloqueia outras goroutines
	//Unlock: Libera para outras goroutines
	//Evita race conditions (conflitos de dados)

	s.mutex.Lock()
	s.clientes[conn] = cliente
	s.mutex.Unlock()
	
	return cliente
}

// remove um cliente do servidor
func (s *Servidor) RemoverCliente(conn net.Conn) {
	s.mutex.Lock()
	delete(s.clientes, conn)
	s.mutex.Unlock()
	conn.Close()
}

// Broadcast envia uma mensagem para todos os clientes
func (s *Servidor) Broadcast(mensagem string, remetente net.Conn) {
	//permite múltiplas leituras simultâneas
	//percorre todos os clientes conectados
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	for conn := range s.clientes {
		//envia a mensagem para todos, exceto o remetente
		if conn != remetente {
			fmt.Fprintf(conn, "%s\n", mensagem)
		}
	}
}

// retorna a lista de clientes conectados
func (s *Servidor) ListarClientes() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	var clientes []string
	for _, cliente := range s.clientes { 
		clientes = append(clientes, cliente.nickname)
	}
	
	return strings.Join(clientes, ", ")
}

//processa uma mensagem recebida
func (s *Servidor) ProcessarMensagem(conn net.Conn, mensagem string) {
	cliente := s.clientes[conn]
	
	// comandos especiais tipo nick list ou quit
	if strings.HasPrefix(mensagem, "/nick ") {
		novoNick := strings.TrimSpace(strings.TrimPrefix(mensagem, "/nick "))
		if novoNick != "" {
			antigoNick := cliente.nickname
			cliente.nickname = novoNick
			s.Broadcast(fmt.Sprintf("*** %s agora eh conhecido como %s", antigoNick, novoNick), conn)
		}
		return
	}
	
	if mensagem == "/list" {
		lista := s.ListarClientes()
		fmt.Fprintf(conn, "*** users online: %s\n", lista)
		return
	}
	
	if mensagem == "/quit" {
		s.Broadcast(fmt.Sprintf("*** %s saiu do chat", cliente.nickname), conn)
		s.RemoverCliente(conn)
		return
	}
	
	// msg normal
	if strings.TrimSpace(mensagem) != "" {
		mensagemCompleta := fmt.Sprintf("[%s]: %s", cliente.nickname, mensagem)
		s.Broadcast(mensagemCompleta, conn)
	}
}

// gerencia a comunicação com um cliente específico
func (s *Servidor) ManipularCliente(conn net.Conn) {
	defer s.RemoverCliente(conn)
	
	cliente := s.AdicionarCliente(conn)
	
	// enviar mensagem de boas-vindas
	fmt.Fprintf(conn, "*** bem-vindo ao chat! seu nickname é: %s\n", cliente.nickname)
	fmt.Fprintf(conn, "*** comandos disponiveis:\n")
	fmt.Fprintf(conn, "*** /nick <nome> - Alterar nickname\n")
	fmt.Fprintf(conn, "*** /list - Listar usuários online\n")
	fmt.Fprintf(conn, "*** /quit - Sair do chat\n")
	
	s.Broadcast(fmt.Sprintf("*** %s entrou no chat", cliente.nickname), conn)
	
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		mensagem := scanner.Text()
		s.ProcessarMensagem(conn, mensagem)
	}
	
	if err := scanner.Err(); err != nil {
		log.Printf("erro ao ler mensagem: %v", err)
	}
}

func main() {
	//cria listener TCP na porta 8080
	//cria servidor com mapa vazio
	//Loop infinito aceitando conexões
	//Para cada conexão === inicia uma goroutine separada
	porta := ":8080"
	listener, err := net.Listen("tcp", porta)
	if err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
	defer listener.Close()
	
	servidor := NovoServidor()
	
	fmt.Printf("server de chat iniciado na porta %s\n", porta)
	fmt.Println("Aguardando conexões...")
	
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Erro ao aceitar conexão: %v", err)
			continue
		}
		
		go servidor.ManipularCliente(conn)
	}
} 