package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// developmentPublicURL é o endereço do Vite no docker-compose.yml de desenvolvimento.
const developmentPublicURL = "http://localhost:5173"

// parsePublicURL confere APP_PUBLIC_URL, o endereço pelo qual a rede acessa o sistema. Ele monta os
// links de senha no servidor: o endereço nunca vem do pedido (cabeçalho Host ou a aba do navegador),
// que poderia ser localhost ou ter sido forjado para levar o token a outro site.
//
// Em produção: só https, sem usuário e senha, sem caminho, consulta ou fragmento, e nunca um
// endereço que só vale no próprio computador (localhost, 127.0.0.1, ::1, 0.0.0.0).
// Devolve o endereço normalizado, sem a barra final: "https://192.168.0.50" ou "https://rh.marking.lan:8443".
func parsePublicURL(raw string, development bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if development {
			return developmentPublicURL, nil
		}
		return "", errors.New("APP_PUBLIC_URL é obrigatória em produção (ex.: https://192.168.0.50)")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("APP_PUBLIC_URL inválida: %w", err)
	}
	switch {
	case u.Scheme != "https" && (!development || u.Scheme != "http"):
		return "", errors.New("APP_PUBLIC_URL precisa começar com https://")
	case u.Host == "" || u.Hostname() == "":
		return "", errors.New("APP_PUBLIC_URL precisa ter o endereço do servidor")
	case u.User != nil:
		return "", errors.New("APP_PUBLIC_URL não pode ter usuário nem senha")
	case (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "":
		return "", errors.New("APP_PUBLIC_URL deve ter só o endereço, sem caminho (ex.: https://192.168.0.50)")
	case !development && onlyLocal(u.Hostname()):
		return "", fmt.Errorf("APP_PUBLIC_URL %q só funciona no próprio servidor: use o IP ou o nome na rede", u.Hostname())
	}
	if port := u.Port(); port != "" {
		if _, err := net.LookupPort("tcp", port); err != nil {
			return "", fmt.Errorf("APP_PUBLIC_URL com porta inválida: %s", port)
		}
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

func onlyLocal(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}
