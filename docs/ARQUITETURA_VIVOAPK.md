# Arquitetura pretendida — Mega OTT → interface mínima → aplicação Jellyfin

O [BOOTSTRAP](../BOOTSTRAP.md) é o contrato obrigatório. A nova arquitetura é pretendida, não instalada.

```text
Aplicação oficial Jellyfin (cliente)
    HTTPS: serveriptv.duckdns.org
    API Jellyfin compatível
            ↕
VivoAPK — interface autónoma mínima de tradução
    sessão autorizada + catálogo sob pedido + passagem de media
            ↕
Mega OTT — Xtream Codes
```

Não existe chamada a um servidor oficial do Jellyfin nesta arquitetura. O conector responde ao protocolo público Jellyfin. A implementação independente do Polyfin é referência, não instalação obrigatória. Estudar a descoberta, autenticação, DTOs, paginação, imagens, bibliotecas, EPG e reprodução reais. A base de dados de contas e catálogo de Polyfin não constitui prova de funcionamento sem persistência. O objetivo é limitar o estado ao indispensável, manter autorização, IDs estáveis e cobertura das aplicações; informar qualquer necessidade de persistência adicional antes de introduzi-la. A passagem protege a origem e não baixa a qualidade quando o cliente suporta o formato. O custo de rede, RAM e eventuais conversões indispensáveis deve ser explicitado.

**Produção anterior (congelada):** Nginx → Jellyfin 12.4 → plugin → socket Unix → backend VivoAPK → Mega OTT. O recibo r542 permanece ativo segundo r546. r545 foi bloqueada antes da ativação. Nenhum componente novo instalado. A remoção prévia da arquitetura antiga está autorizada desde 02/12; não voltar a corrigir nem instalar a arquitetura antiga. Higienização física parcial confirmada pelo proprietário em 02/12: snapshot r539 retirado, 3,28 GiB libertados; recuperação ativa preservada. Restantes resíduos sujeitos à verificação de dependências. Ver [ESTADO_PRODUCAO.md](ESTADO_PRODUCAO.md) para hashes e provas.


## Ordem posterior do proprietário — 02/12/2026: desinstalação antes de implementar

O proprietário autorizou expressamente a descontinuação e remoção da arquitetura antiga antes de iniciar a nova, aceitando a indisponibilidade IPTV durante a transição. Esta ordem substitui a obrigação anterior de conservar r542 até à migração. Não criar novos backups nem restaurar versões antigas. Retirar apenas os serviços exclusivos `jellyfin-pink.service` e `vivoapk-backend.service`, os binários, plugin, catálogo, metadados, dados nativos, snapshots, pré-restauros, staging, caches e outros resíduos exclusivos da arquitetura anterior, por procedimento de desinstalação autorizado, depois de verificar que não existem dependências de outros projetos, montagens ou processos. A perda do estado local antigo (contas locais, favoritos, histórico) é consequência da remoção do servidor antigo; as subscrições no Mega OTT não devem ser alteradas. Conservar DuckDNS, TLS, configuração de encaminhamento indispensável, credenciais autorizadas protegidas e infraestrutura comum (Nginx, PostgreSQL, SSH, GitHub/Ferrari/REA e restantes projetos). Não apagar configurações ou bases de dados partilhadas, nem segredos necessários. Não utilizar um bypass de bloqueios remotos. Não declarar remoção efetuada sem prova. A última observação do proprietário ainda mostra os quatro serviços ativos, 20G livres e os dois diretórios da arquitetura antiga com 9,7G no total (du -h, valores arredondados). A desinstalação completa está autorizada, mas não confirmada; a nova arquitetura continua não instalada.
