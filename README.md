# VivoAPK — ligação Mega OTT ao Jellyfin original

**Estado instalado confirmado em 30/11/2026, r513 (atualização de catálogo sobre Jellyfin original r508).** O contrato funcional é o [BOOTSTRAP.md](BOOTSTRAP.md); o [manifesto da versão instalada](docs/ESTADO_PRODUCAO.md) identifica os commits e os ficheiros efetivamente usados.

O cliente abre a aplicação oficial Jellyfin e introduz apenas:
1. Servidor: `https://serveriptv.duckdns.org`
2. Utilizador da subscrição Mega OTT
3. Palavra-passe da subscrição Mega OTT

## Funcionamento atual

O Jellyfin 12.4 original recebe o login. O plugin VivoAPK valida a subscrição através do backend privado, que comunica com o Mega OTT e seleciona a origem oficial apropriada à plataforma. Importa o catálogo autorizado para as entidades nativas Filmes, Séries e Live TV; o Jellyfin apresenta-as e negoceia a reprodução segundo o perfil real do equipamento.

O vídeo passa pela ligação privada da VPS, que não revela a origem do fornecedor. DirectPlay preserva os bytes originais quando o cliente é compatível; quando necessário, o motor nativo Jellyfin/FFmpeg trata da adaptação. Não se cria outro leitor, APK, painel ou armazenamento permanente de filmes e séries.

## Estado e limites

- **Servidor e Web originais restaurados:** 2.820 + 2.348 ficheiros verificados; três DLL modificadas substituídas pelas oficiais; r508 confirmado.
- **Plugin instalado:** fonte `ef3ec44bb375c2f2e8eaf15cebcbb7bc21a01e34`. A atualização r513 integra a consulta conjunta de temporadas/episódios e prioridade aos conteúdos consultados; exige confirmação com novo login na app oficial.
- **Backend instalado:** fonte `68f6496116c3ebcc24b222ea716b14bfdd1efd0a`, conteúdo de 73 ficheiros verificado. Não é necessário recompilá-lo só porque a revisão documental muda.
- **Pendente:** confirmar catálogo integral e reprodução DirectPlay nas aplicações físicas oficiais. Não declarar todos os clientes certificados.
- `jellyfin-pink.service` é o nome herdado do Jellyfin ativo, não o antigo PINK IPTV. Preservar cópias de recuperação e cofre.

[Arquitetura atual](docs/ARQUITETURA_VIVOAPK.md) · [Manifesto de produção](docs/ESTADO_PRODUCAO.md) · [Instalação r513](https://github.com/martaxi-boss/VPS/actions/runs/46526947629)

## Organização do código

`backend/` e `jellyfin-auth/` são os dois componentes do conector ativo. `infra/` contém instalação e recuperação, não um terceiro servidor de vídeo. `docs/` e a história Git retêm provas antigas. Os README internos de backend/plugin/infra e os relatórios datados documentam etapas históricas; não utilizar afirmações antigas como configuração de produção. O manifesto e o contrato atual têm precedência.

A branch operacional é `vivoapk/authorized-http-media-20261126`. A antiga `main` tem história divergente e não pode ser instalada nem fundida automaticamente. Não usar os antigos procedimentos de patch de DLL. CI de compilação/isolamento e compatibilidade stock não equivale a teste físico. Não iniciar experiências de encoder sem necessidade comprovada.
