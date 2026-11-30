# Arquitetura única — Mega OTT → Jellyfin original

O [Bootstrap](../BOOTSTRAP.md) é o contrato obrigatório. Estado comprovado em [ESTADO_PRODUCAO.md](ESTADO_PRODUCAO.md).

```text
App oficial Jellyfin
  https://serveriptv.duckdns.org + utilizador/password Mega OTT
       |
Nginx -> Jellyfin 12.4 original
       | plugin: autenticação, catálogo, metadados e fonte autorizada
       | socket Unix privado
       v
Backend VivoAPK -> Mega OTT / Xtream (DNS autorizado por plataforma)
```

O DuckDNS é o endereço público, não uma tradução da API Xtream. O conector é a adaptação indispensável para comunicar com as interfaces suportadas pelo Jellyfin. Não expõe as origens ou credenciais Mega OTT ao cliente. Não descarrega ficheiros multimédia completos; a media passa pela ligação privada necessária. Preservar os bytes originais quando o cliente suporta DirectPlay; qualquer adaptação de reprodução fica a cargo do Jellyfin original. Não impor formatos.

**Estado efetivo:** o núcleo e a Web são oficiais. O plugin contém ainda proteções privadas de transporte e uma política própria de janela HLS ativada; estas não são características stock e não constituem autorização para acrescentar novos mecanismos. Preservar as proteções atuais durante a higiene, não reativar protótipos, e retirar apenas redundâncias demonstradas. A monitorização periódica de subscrições estava desativada na última auditoria; não afirmar revogação contínua sem prova.

O catálogo de produção ainda não corresponde ao pretendido: a captura real mostra 163.256 filmes, muitos sem cartaz. As referências a imagens fornecidas nas listagens são descartadas pelo parser backend atual, que volta a consultar categorias para obter cada imagem. A próxima alteração funcional, separada desta limpeza, deve utilizar os dados já recebidos e a integração nativa de imagens e catálogo, mantendo isolamento por subscrição e segredos privados.

Sem novo player, APK, painel, DLL modificada do núcleo, ensaios do player, experiências de encoder ou novos serviços paralelos. As ferramentas de instalação não integram a reprodução.
