# QuietProxy no Raspberry Pi

[English](../README.md) · [Atualizar da beta 1](#atualizar-da-beta-1) · [Acessar pelo celular](#acessar-pelo-celular)

A proposta é simples. Configure o proxy uma vez em um aplicativo compatível.
Quando quiser um tempo longe das mensagens, abra o painel e toque em
**Pausar proxy**. Para permitir novas conexões, toque em **Retomar proxy**.

A beta 2 está em desenvolvimento na branch `main`. O botão controla as duas
rotas do proxy juntas. O aplicativo pode usar uma conexão direta, e as
notificações podem continuar chegando. Teste antes de depender da pausa.

## Primeira instalação

Em um Raspberry Pi com Linux de 64 bits, Git, Docker Engine e Compose v2,
execute estes comandos. Se já instalou a beta 1, siga a seção de atualização.

```sh
git clone https://github.com/erickfaria/QuietProxy.git
cd QuietProxy
./scripts/setup.sh
docker compose ps
```

O instalador cria o arquivo privado `.env` com uma senha aleatória. Para
consultá-la em um terminal privado, use `sed -n 's/^ADMIN_PASSWORD=//p' .env`.
O usuário padrão é `admin`. O encaminhamento começa pausado a cada reinício.

Por padrão, o painel só aceita acesso local. Para abri-lo de outro computador,
substitua `usuario@raspberrypi` pelo destino SSH do seu Pi e execute o comando
no computador.

```sh
ssh -N -L 19090:127.0.0.1:9090 usuario@raspberrypi
```

Com o túnel aberto, acesse [o painel em português](http://127.0.0.1:19090/?lang=pt)
no computador. Para fechar o túnel, pressione Ctrl+C no terminal.

## Atualizar da beta 1

Entre na pasta da instalação original. Confira se há arquivos modificados
e preserve suas alterações locais antes de continuar. Se personalizou
`compose.yaml`, guarde uma cópia e transfira as configurações locais para
`.env` ou `compose.override.yaml`.

```sh
git status --short
(umask 077; set -C; cat .env > ../quietproxy-beta1.env.backup)
```

Confirme que a cópia foi criada. Se o arquivo já existir, escolha outro nome.
Mantenha o `.env` atual e execute na mesma pasta:

```sh
git fetch origin main
git switch --detach FETCH_HEAD
git rev-parse --short HEAD
docker compose config --quiet
docker compose up -d --build
docker compose ps
```

Isso instala a revisão atual da `main`, inclusive se você clonou uma tag.
A recriação do contêiner encerra as conexões existentes. Recarregue a página
para renovar o token do formulário. Se o seu painel já usava a porta 8095,
continue no mesmo endereço. Veja também [como voltar à beta 1](RELEASE.md#roll-back).

## Acessar pelo celular

Para publicar o painel e o proxy em uma rede privada, edite as linhas
correspondentes no `.env`. Substitua o IP de exemplo pelo endereço do Pi
na sua rede ou VPN. Preserve a senha existente.

```dotenv
ADMIN_IP=192.168.1.93
ADMIN_PORT=8095
PROXY_IP=192.168.1.93
CHAT_PORT=5222
MEDIA_PORT=7777
```

O HTTP simples transmite as credenciais sem criptografia. Prefira uma VPN
privada criptografada ou [configure HTTPS](NETWORK.md#optional-https).
Se quiser dispensar o login, adicione `ADMIN_AUTH_ENABLED=false`. Nesse modo,
**qualquer dispositivo que alcance a porta administrativa poderá controlar
o proxy e a API**. Não encaminhe as portas para a internet.

Aplique com `docker compose up -d`. No exemplo acima, abra
`http://192.168.1.93:8095/?lang=pt&theme=dark`. Você pode cadastrar esse
endereço como atalho no seu dashboard. Consulte o
[exemplo de widget](NETWORK.md#homepage-and-other-launchers).

No aplicativo, use o endereço do Pi, a porta de conversa 5222 com TLS
externo do proxy desligado e a porta de mídia 7777. A porta 8095 serve
apenas ao painel e à API. O TLS do painel é independente do tráfego do app.

## Conferir a instalação

1. Toque em **Retomar proxy** e confira se o painel indica **Ativo**.
2. Verifique o envio e o recebimento de uma mensagem e de uma mídia de teste.
3. Toque em **Pausar proxy** durante uma transferência. Confira se o painel
   permanece acessível. Registre se o aplicativo continua trocando dados.
4. Retome e observe a reconexão e a entrega de mensagens pendentes.

Se aparecer erro 403, recarregue a página no endereço original. Se o erro
persistir, confira se algum intermediário altera o domínio ou a porta.
Para investigar falhas de inicialização, use `docker compose logs --tail=50 quietproxy`.
Não compartilhe a senha, o arquivo `.env` ou dados das conversas.
