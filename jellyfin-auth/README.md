# Integração nativa Jellyfin 12.4 → VivoAPK Mega OTT

## Leitura privada de ficheiros — candidata de 30/11/2026

O backend passa a consumir leituras consecutivas da mesma resposta HTTP
validada, sem abrir outra ligação por cada bloco. Uma resposta tem no máximo
32 MiB e é lida incrementalmente: cada operação privada continua limitada a
4 MiB, com verificação atual de autorização antes e depois. O leitor mantém no
máximo64 KiB de enquadramento pendente; não guarda o ficheiro nem reutiliza
bytes entre respostas. Saltos,20s, limites da resposta e EOF fecham/substituem a
ligação; Stop ou recusa antes/depois da leitura fecham-na imediatamente.
TLS, DNS/IP públicos pinados, redirecionamentos e enquadramento continuam a
usar o leitor existente. Não há outro endpoint, leitor de vídeo ou serviço.

Protótipo real r481/run46460997519: episódio Web oficial desktop/mobile em
9.088s/9.038s contra28.015s no ensaio anterior; filme4K HEVC/AAC em cópia
chegou à amostra em16.996s contra31.540s. Imagem/áudio/Stop/limpeza passaram,
10 testes sintéticos e todas as ligações fechadas. Estes valores são ensaios
isolados; a implementação normal ainda precisa dos seus próprios gates.

Limite separado comprovado: neste filme HEVC10bit4K, mesmo a conversão sem
rede foi0.284× (veryfast) /0.549× (ultrafast). Não prometer4K H264 contínuo
nesta VPS nem forçar DirectPlay em perfis incompatíveis. Preservar a origem
nos clientes que o próprio Jellyfin considere compatíveis. Produção inalterada.


**Etapa 1 — conector de autenticação, sem exposição de media na VPS.**

Esta pasta contém um plugin C# original que usa o contrato oficial de plugins
Jellyfin 12.4/.NET 10, com `IAuthenticationProvider`, para validar o login
do cliente no backend **já instalado** em
`/srv/projects/Vivoapk/run/backend.sock` (socket Unix privado).

## Regra de funcionamento

- App oficial Jellyfin: configurar uma vez o único servidor
  `https://serveriptv.duckdns.org`.
- Ecrã normal Jellyfin: apenas username/password da subscrição Mega OTT.
- A implementação consulta `POST /v1/session/resolve`, pelo socket privado,
  através do mesmo motor que servia a APK PINK.
- Subscrições não existentes em Jellyfin podem criar **uma identidade interna
  restringida** sem nova palavra-passe local.
- **Nunca sequestra identidades existentes**: `pink-admin` e contas de outros
  fornecedores não são modificadas.
- **Desativado por omissão na fonte**: `PluginConfiguration.Enabled=false`; a configuração privada de produção foi ativada após backup e inspeção do administrador, em [Ferrari #45090113991](https://github.com/martaxi-boss/VPS/actions/runs/45090113991).
- Não grava credenciais Mega OTT em logs nem em ficheiros do Jellyfin.
- Nenhum DNS Mega é introduzido pelo cliente ou incorporado na aplicação.

## Estado e limites atuais

O teste com a aplicação servidora Jellyfin 12.4 real (descartável) passou em [GitHub Actions #45086626328](https://github.com/martaxi-boss/Vivoapk/actions/runs/45086626328): login de administrador preservado, criação automática de utilizador com credenciais Mega fictícias, rejeição de password errada. **Não é um teste com Mega OTT verdadeiro nem com a VPS de produção.**

**Estado de implantação:** instalado no diretório oficial de plugins da VPS ([Ferrari #45090003933](https://github.com/martaxi-boss/VPS/actions/runs/45090003933)), ativo ([#45090113991](https://github.com/martaxi-boss/VPS/actions/runs/45090113991)) e verificado novamente ([#45090435057](https://github.com/martaxi-boss/VPS/actions/runs/45090435057)). Ambos os sockets respondem e os serviços PINK/VivoAPK/Jellyfin permanecem ativos. O registo de `pink-admin` foi preservado, mas o login administrativo com a password original não foi testado separadamente.

Este plugin **não apresenta** canais, filmes e séries no Jellyfin ainda.
A obtenção de catálogo por utilizador e a revogação de sessões ativas quando
a assinatura termina exigem uma segunda integração segura. Não é correto usar
uma playlist Xtream global: Jellyfin indexa canais globalmente e isso pode
misturar subscrições.

A reprodução sem retransmissão de media pela VPS, exigida pelo proprietário,
também continua por confirmar em testes reais. Alguns clientes Jellyfin
precisam que a origem seja acessível diretamente; endereços `http://` do
Mega OTT podem falhar em clientes `https://` ou expor URLs diretas.

## Testes e compilação

CI: `.github/workflows/vivoapk-jellyfin-auth-ci.yml` prepara .NET SDK 10,
compila contra `Jellyfin.Controller==12.4.0`, e executa testes sintéticos
com `HttpMessageHandler` artificial sem usar a API Mega ou credenciais.
O plugin foi instalado e ativado na VPS com backup e salvaguardas de rollback. **Isto não valida o serviço completo**: a autenticação positiva com cliente Mega OTT real, a segregação de catálogo e a reprodução continuam por testar.

As referências públicas de API foram contrastadas com os plugins oficiais
Jellyfin LDAP e o exemplo MIT Jellyfin/Authelia, sem copiar o código
dos plugins, das suas credenciais ou da sua configuração.
