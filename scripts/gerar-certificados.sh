#!/usr/bin/env bash
# Gera o certificado HTTPS do servidor, assinado pela CA interna da Marking.
#
# Uso:  scripts/gerar-certificados.sh [IP ou nome ...]
#       Sem argumentos, usa o primeiro IP da máquina (hostname -I). localhost e 127.0.0.1 entram sempre.
#
# Na primeira vez também cria a CA (ca/ca.crt e ca/ca.key, válida por 10 anos).
#   - ca/ca.crt é público: é ele que se instala nos computadores da rede.
#   - ca/ca.key é secreto: copie para um pen drive guardado e apague do servidor.
#     Para renovar, aponte CA_DIR para o pen drive: CA_DIR=/media/pendrive/ca scripts/gerar-certificados.sh
#
# Resultado em certs/: servidor.crt, servidor.key (lidos pelo nginx) e ca.crt (cópia para distribuir).
# O certificado do servidor vale 397 dias. Depois de gerar, reinicie o frontend:
#   docker compose -f docker-compose.prod.yml restart frontend
set -euo pipefail

cd "$(dirname "$0")/.."
CA_DIR=${CA_DIR:-ca}
CERTS_DIR=certs
CA_DAYS=3650
SERVER_DAYS=397

names=("$@")
if [ ${#names[@]} -eq 0 ]; then
	ip=$(hostname -I 2>/dev/null | awk '{print $1}' || true)
	if [ -z "$ip" ]; then
		echo "Não descobri o IP da máquina. Informe: scripts/gerar-certificados.sh 192.168.0.50" >&2
		exit 1
	fi
	names=("$ip")
fi

# Nomes alternativos (SAN): o navegador só aceita o certificado nos endereços listados aqui.
san="DNS:localhost,IP:127.0.0.1"
for name in "${names[@]}"; do
	if [[ $name =~ ^[0-9]+(\.[0-9]+){3}$ ]]; then
		san+=",IP:$name"
	elif [[ $name =~ ^[A-Za-z0-9.-]+$ ]]; then
		san+=",DNS:$name"
	else
		echo "Endereço inválido: $name" >&2
		exit 1
	fi
done

umask 077
mkdir -p "$CA_DIR" "$CERTS_DIR"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

if [ ! -f "$CA_DIR/ca.key" ]; then
	if [ -f "$CA_DIR/ca.crt" ]; then
		echo "Há $CA_DIR/ca.crt sem a chave. Aponte CA_DIR para a pasta do pen drive." >&2
		exit 1
	fi
	echo "Criando a CA interna em $CA_DIR (válida por $CA_DAYS dias)..."
	openssl ecparam -name prime256v1 -genkey -noout -out "$CA_DIR/ca.key"
	cat >"$work/ca.cnf" <<-EOF
		[req]
		distinguished_name = dn
		prompt = no
		[dn]
		O = Marking
		CN = Marking CA interna
		[v3_ca]
		basicConstraints = critical, CA:TRUE, pathlen:0
		keyUsage = critical, keyCertSign, cRLSign
		subjectKeyIdentifier = hash
	EOF
	openssl req -new -x509 -key "$CA_DIR/ca.key" -sha256 -days "$CA_DAYS" \
		-config "$work/ca.cnf" -extensions v3_ca -out "$CA_DIR/ca.crt"
	chmod 644 "$CA_DIR/ca.crt"
fi

echo "Gerando o certificado do servidor para: ${san//,/ }"
openssl ecparam -name prime256v1 -genkey -noout -out "$work/servidor.key"
cat >"$work/servidor.cnf" <<EOF
[req]
distinguished_name = dn
prompt = no
[dn]
O = Marking
CN = ${names[0]}
EOF
openssl req -new -key "$work/servidor.key" -config "$work/servidor.cnf" -out "$work/servidor.csr"
cat >"$work/servidor.ext" <<EOF
basicConstraints = critical, CA:FALSE
keyUsage = critical, digitalSignature
extendedKeyUsage = serverAuth
subjectAltName = $san
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
EOF
openssl x509 -req -in "$work/servidor.csr" -CA "$CA_DIR/ca.crt" -CAkey "$CA_DIR/ca.key" \
	-CAcreateserial -CAserial "$work/ca.srl" -sha256 -days "$SERVER_DAYS" \
	-extfile "$work/servidor.ext" -out "$work/servidor.crt" 2>/dev/null
openssl verify -CAfile "$CA_DIR/ca.crt" "$work/servidor.crt" >/dev/null

# Troca os arquivos de uma vez: o nginx nunca lê um par incompleto.
cp "$CA_DIR/ca.crt" "$work/ca.crt"
chmod 644 "$work/servidor.crt" "$work/ca.crt"
# O nginx roda como o usuário 101 dentro do container e precisa ler a chave.
chmod 640 "$work/servidor.key"
mv -f "$work/servidor.key" "$CERTS_DIR/servidor.key"
mv -f "$work/servidor.crt" "$CERTS_DIR/servidor.crt"
mv -f "$work/ca.crt" "$CERTS_DIR/ca.crt"
chmod 755 "$CERTS_DIR"
if [ "$(uname -s)" = Linux ] && [ "$(id -u)" != 101 ]; then
	echo "Dando a chave ao usuário do nginx (uid 101). Pode pedir a sua senha do sudo."
	sudo chown 101:"$(id -g)" "$CERTS_DIR/servidor.key"
fi

echo
openssl x509 -in "$CERTS_DIR/servidor.crt" -noout -subject -enddate -ext subjectAltName
echo
echo "Pronto. Reinicie o frontend: docker compose -f docker-compose.prod.yml restart frontend"
if [ -f "$CA_DIR/ca.key" ] && [ "$CA_DIR" = ca ]; then
	echo "IMPORTANTE: copie a pasta $CA_DIR/ para um pen drive e apague $CA_DIR/ca.key deste computador."
fi
