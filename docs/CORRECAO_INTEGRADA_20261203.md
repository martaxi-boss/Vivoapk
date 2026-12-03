# Correção integrada das lacunas — 03/12/2026

Estado: implementação candidata no GitHub, validação consolidada pendente. **NO-GO VPS.**

## Contrato preservado

Jellyfin original, login em https://serveriptv.duckdns.org com username/password Mega OTT fornecidos pelo cliente. DNS normal e Samsung/LG descobertos apenas pela autorização individual. Sem redirect do cliente à origem, outro servidor/player, API alternativa, alteração de tokens ou preparação da VPS. Polyfin v0.101.1 permanece o núcleo. O PostgreSQL existente será utilizado com o schema dedicado e permissões mínimas, apenas após autorização.

## Delta e validação

| Lacuna da auditoria | Implementação candidata | Evidência a obter |
|---|---|---|
| URL Xtream em claro em iptv_entries | Cofre nativo AES-GCM; abertura em leitura, replay e saúde; rejeição de arranque comercial com registos antigos em claro | Fonte privada diferida, inspeção SQL, recuperação do endereço e update de saúde |
| Quota normal/Smart TV | Reserva nativa partilhada pelo proprietário comercial; limite da autorização e do fornecedor; VOD e manifestos/segmentos sujeitos à reserva | Teste entre origens e subscrições, mais regressões de feeds/FFmpeg; confirmar ligações físicas simultâneas na aceitação |
| Imagens sem autorização | Tags autenticadas com âmbito de item, dispositivo e tempo; verificação da sessão e do acesso à origem; sem cache HTTP pública | Teste de alteração de tag/item/expiração; verificar revogação efetiva e clientes que carregam imagens anonimamente |
| Catálogo privado em escala | Fonte pessoal diferida, fixture confinada apenas injetada em testes, cifragem, login nativo, refresh e verificação de cardinalidade | 163466 filmes, 65713 séries e 7611 entradas sintéticas de TV (fixture); medir duração, RSS e base SQL |
| Revogação durante publicação | Verificação final e bloqueio da linha do proprietário comercial durante commit do catálogo | Regressão de autorização e transação; comprovar corrida de revogação durante COPY |
| Retry-After na autenticação | Encaminhamento de 429/503 ao backoff persistente existente | Teste de recusa de autenticação e de persistência/restart |
| Retirada de catálogo | Após revogação definitiva/expiração, desativação e retirada das fontes do utilizador, usando limpeza nativa; não apagar conta; omitir identidades já sem fontes e sessões da revalidação periódica | Teste de ciclo de vida; verificar retenção dos favoritos/histórico e renovação |
| Cache de imagens | Desativada a pasta de cache/aquecimento de imagens em modo comercial; conserva mecanismo nativo de cache RAM limitada | Regressões de cartazes e logos; medir ocupação e respostas |

Não se alteram os testes anteriores para os fazer passar. A suite consolidada mantém Contract/Media, race detector, PostgreSQL 16 no runner e FFmpeg oficial pinado. O teste de escala antigo é substituído por uma via mais exigente de igual cardinalidade, não reduzida. Novos testes explícitos são obrigatórios no gate restrito.

## Limites que não podem ser confundidos com aprovação

- A cifragem referida cobre a coluna URL de entradas de canais identificada na auditoria. Testar também todos os demais campos e logs derivados antes de certificar ausência de segredos. A guarda de arranque recusa dados históricos em claro: nenhuma migração destrutiva desses dados é autorizada.
- Reserva lógica nativa comum a uma versão não é ainda prova de que um fornecedor conte sondagens, ranges e segmentos como uma única ligação física. Testar concorrência, mudança de DNS, Stop e libertação com o fornecedor autorizado.
- Tags de imagens sem cabeçalhos são capacidades temporárias e revogáveis associadas ao dispositivo; aceitação real nas cinco plataformas e testes completos de isolamento/revogação continuam obrigatórios.
- Confirmar transição de estados de catálogo em primeiro login e rotação sem truncamento, latência de pesquisa na escala real e preservação de dados pessoais após retirada/renovação; nenhuma alteração global a PostgreSQL ou índices opcionais sem autorização.
- Não se executou Mega OTT real, apps oficiais reais, VPS nem recuperação de produção. Obter SHA256 e evidências do novo artefacto exato, smoke isolado e comparação com Polyfin antes de decidir o próximo gate. Não reutilizar o pacote histórico. Aprovação explícita para qualquer preparação da VPS.
