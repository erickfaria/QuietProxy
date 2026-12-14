# QuietProxy no Raspberry Pi

**Be connected on your own terms.**

Escolha quando ficar disponível sem desligar a internet do celular.
O painel indica se o proxy permite conexões daquele perfil. Chamadas,
notificações, dispositivos vinculados e conexões diretas podem continuar.

## Atualizar da rc.1

Antes de iniciar a rc.2, faça um [backup local](RELEASE.md#local-backup-and-migration)
com `export --include-accounts` para preservar também as contas. Proteja o
arquivo, que contém hashes de senha. Guarde o .env e o Compose adicional.
[Extraia a rc.2 em outra pasta](RELEASE.md#release-archive-without-git),
copie os arquivos privados e mantenha o mesmo nome de projeto para usar
o volume existente. Execute `docker compose up -d --build` e confira
os perfis e horários. O Compose requer `/etc/localtime` no servidor.
A rc.1 não lê todos os campos novos. Para voltar, use o backup anterior
em um volume vazio.

### Criar um perfil

1. Toque em **Criar perfil**, digite um nome e confirme. A opção aparece
   para o administrador e em instalações sem login.
2. Em **Dados de conexão**, veja o endereço e as portas. Se o servidor
   do proxy usar outro endereço, configure `PROXY_HOST` no .env.
3. No Docker, se as portas ainda não estiverem publicadas, mescle o trecho
   exibido no `compose.override.yaml`. Preserve as portas existentes e use
   `docker compose up -d`. A recriação interrompe as conexões por instantes.
   Não repita o perfil criado pela tela em `EXTRA_PROFILES`.
4. Configure o aparelho com o par indicado. O perfil começa pausado e tem
   horários, pausas e permissões independentes. Para renomear, abra
   **Programação semanal**. O endereço do perfil permanece igual.

**Perfis da casa** mostra o estado e as conexões TCP abertas de cada perfil
autorizado. Um aparelho pode abrir vários fluxos ou ficar ocioso. O número
não informa se a pessoa está online.

### Hora e data

O Compose lê `/etc/localtime` do servidor em modo somente leitura.
Perfis novos e agendas vazias desabilitadas no antigo padrão UTC seguem
o servidor. Agendas preenchidas mantêm o fuso anterior. Para adotar o
horário do servidor, apague o **Fuso personalizado** e salve. Confira
**Agora** no painel. Se mudar o fuso do Linux, recrie o container.

Em **Programação semanal**, escolha DD-MM-YYYY (padrão), DD/MM/YYYY,
YYYY-MM-DD ou MM/DD/YYYY. O seletor nativo de data e hora segue o idioma
do navegador. O horário escolhido é interpretado no fuso do perfil.

### Widget para o Homepage

Use `/widget?lang=pt` para a casa ou `/widget/home2?lang=pt` para um perfil.
Para incorporar o widget, configure `WIDGET_ORIGIN=http://home.lan:3000`
no .env com o endereço real do **Homepage**, sem barra no fim. Execute
`docker compose up -d`. Exemplo para o `services.yaml`

```yaml
- Casa:
    - QuietProxy:
        href: http://192.168.1.93:8095/?lang=pt
        widget:
          type: iframe
          name: quietproxy-casa
          src: http://192.168.1.93:8095/widget?lang=pt
          classes: h-60
```

O widget atualiza a cada 30 segundos. Toque em um perfil para abrir
os controles. Use HTTPS nos dois serviços se o dashboard usar HTTPS.
Se o navegador impedir a autenticação dentro do quadro, use o atalho
direto ou o [Custom API](NETWORK.md#homepage-and-other-launchers).
Nunca inclua senhas na URL.

## Instalação

**A [v1.0.0-rc.2](https://github.com/erickfaria/QuietProxy/releases/tag/v1.0.0-rc.2) é uma versão de teste.**
Ainda falta validar esta versão no Raspberry Pi e no Android reais.
Guarde a instalação anterior para poder voltar à beta 2. Uma decisão
manual de permitir conexões agora continua valendo após reiniciar.

Baixe o
[arquivo da versão](RELEASE.md#release-archive-without-git) em um diretório
novo. O servidor precisa de curl, tar, Docker e Compose v2. Em uma instalação
nova, execute `./scripts/setup.sh` para gerar a senha em .env e iniciar.
Se já preparou o .env, use `docker compose up -d --build`.

O painel abre em http://127.0.0.1:9090/?lang=pt no próprio servidor.
O usuário inicial é `admin`. Guarde a senha de pelo menos 24 caracteres
e proteja o .env com permissão 0600. Em rede confiável, você pode configurar
`ADMIN_AUTH_ENABLED=false` sem senha. **Todos que alcançarem o painel
terão controle de todos os perfis.** A proteção contra CSRF permanece.

## Acessar pelo celular

Use o endereço privado do servidor. Exemplo para acrescentar ao .env
sem repetir chaves já existentes

```dotenv
ADMIN_IP=192.168.1.93
ADMIN_PORT=8095
PROXY_IP=192.168.1.93
```

Execute `docker compose up -d`. Abra
http://192.168.1.93:8095/profiles/main?lang=pt e adicione à tela inicial.
HTTP transmite credenciais sem criptografia. Prefira HTTPS ou VPN privada.
Veja [DNS local, Tailscale, WireGuard e Homepage](NETWORK.md).
Não exponha as portas à internet.

Toque em **Permitir conexão**. No Android, abra o aplicativo de mensagens,
entre em Configurações → Armazenamento e dados → Proxy e configure o endereço
do servidor, a porta de conversa 5222 sem TLS externo do proxy e a de mídia
7777. Ative o uso do proxy. Teste uma mensagem, pause pelo painel e permita
novamente. A retomada depende da reconexão do aplicativo.

## Perfis e contas

O perfil `main` conserva as portas originais. Para criar `work`, acrescente
`EXTRA_PROFILES=work:5223:7778` ao .env e publique as duas portas no
[Compose adicional](HOMELAB.md#profiles). Execute `docker compose up -d`.
A recriação interrompe todas as conexões por alguns instantes. Configure o
segundo aparelho com esse par e salve o atalho `/profiles/work?lang=pt`.

Cada par tem controle próprio. O acesso às portas de encaminhamento não
exige login. Restrinja a rede se uma pessoa não puder usar as portas de
outra. Para limitar o painel e a API, mantenha a autenticação e
[crie contas locais](HOMELAB.md#local-accounts). O administrador controla
todos os perfis. A instalação pessoal pode funcionar sem contas.

## Programação e pausas

Em **Programação semanal**, ajuste o nome e o fuso, por exemplo
`America/Sao_Paulo`. Marque a programação, preencha os horários **permitidos**
e salve. Para copiar, escolha o dia de origem e um dia de destino, os dias
úteis ou o fim de semana. Edite o texto ou apague os horários para excluí-los.

- `09:00-12:00,14:00-18:00` permite dois períodos.
- `00:00-24:00` permite o dia inteiro. Em branco, o dia não acrescenta períodos.
- `22:00-02:00` continua até as duas do dia seguinte, mesmo que ele esteja em branco.

O botão principal vale até nova intervenção. Para uma exceção, escolha
**Pausar por** ou **Permitir por** e toque na duração. Em **Mais opções**,
escolha até amanhã ou uma data e hora no fuso do perfil. Uma nova decisão
substitui a anterior. **Voltar ao modo automático** cancela a exceção.

A prioridade é decisão manual permanente, exceção válida, programação
habilitada e padrão do perfil. Salvar horários preserva a exceção.
Quando ela termina, a permissão pode permanecer igual. A próxima mudança
indica quando o encaminhamento realmente vai mudar.

## Atualizar da beta 2

1. Anote o nome do projeto com `docker compose ls`. Preserve a pasta antiga,
   o .env, os certificados e os ajustes do Compose.
2. Extraia a nova versão em outra pasta. Siga os [comandos de atualização](RELEASE.md#upgrade-from-beta-2)
   para copiar os arquivos privados sem sobrescrever e manter o mesmo nome
   de projeto, endereços, portas e autenticação.
3. Execute `docker compose up -d --build` com o nome original do projeto.
   Recarregue o painel. O volume novo inicia pausado. O aplicativo mantém
   as configurações da beta 2. Reinícios posteriores restauram a política
   e descartam exceções vencidas.

Para voltar, pare a v1 e suba a pasta antiga com o mesmo nome de projeto.
A beta 2 ignora o volume novo e começa pausada. Nunca use `down -v` se
quiser manter os dados. Veja [backup e restauração](RELEASE.md#local-backup-and-migration).
A exportação comum exclui contas. A opção `--include-accounts` inclui nomes,
permissões e hashes de senha. Proteja esses arquivos e guarde o .env à parte.

## Validação

Na beta 2, o usuário confirmou pausa e retomada em um aplicativo Android,
painel disponível durante a pausa e acesso sem senha em um Raspberry Pi
ARM64 com Debian e um único container. A v1 precisa de nova validação
nesse ambiente. Os testes automatizados usam conexões locais de teste.
