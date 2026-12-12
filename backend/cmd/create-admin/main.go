// Comando create-admin cria o primeiro administrador ou redefine a senha de um existente.
// A senha é pedida no terminal, sem aparecer na tela nem no histórico de comandos.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/config"
	"internaljobsite/internal/platform/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "create-admin:", err)
		os.Exit(1)
	}
}

func run() error {
	email := flag.String("email", "", "e-mail do administrador")
	name := flag.String("name", "", "nome do administrador")
	reset := flag.Bool("reset-password", false, "troca a senha de quem já tem uma")
	flag.Parse()
	if *email == "" || *name == "" {
		return errors.New(`use: create-admin -email pessoa@empresa.example -name "Nome da Pessoa"`)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	password, err := readPassword()
	if err != nil {
		return err
	}
	service, err := accounts.NewService(pool)
	if err != nil {
		return err
	}
	err = service.SaveAdmin(ctx, *email, *name, password, *reset)
	if errors.Is(err, accounts.ErrAdminHasPassword) {
		return fmt.Errorf("%w; para trocar, repita com -reset-password", err)
	}
	if err != nil {
		return err
	}
	fmt.Println("Administrador pronto:", *email)
	return nil
}

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd()) // #nosec G115 -- descritor de arquivo, sempre pequeno
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("rode em um terminal para digitar a senha")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	first, err := prompt(fd, "Senha (12 caracteres ou mais): ")
	if err != nil {
		return "", err
	}
	second, err := prompt(fd, "Repita a senha: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("as senhas não são iguais")
	}
	return first, nil
}

func prompt(fd int, label string) (string, error) {
	fmt.Print(label)
	value, err := term.ReadPassword(fd)
	fmt.Println()
	return string(value), err
}
