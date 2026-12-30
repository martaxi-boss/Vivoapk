# Perfis adicionais de reprodução

O ensaio usa sete perfis de cliente guardados pelo Polyfin e quatro perfis adicionais gerados em 30 de dezembro de 2026. A comparação refere-se aos pedidos e às respostas do servidor. Não certifica versões de firmware, processadores, legendas no ecrã ou desempenho de um aparelho físico.

| Perfil | Como foi obtido |
| --- | --- |
| desktop | [Jellyfin Desktop](https://github.com/jellyfin/jellyfin-desktop/blob/0870bdcbbb54a0cf9dc6fb1daf52cdbb6c8667ae/native/nativeshell.js), função getDeviceProfile, saída áudio estéreo, conversão forçada desligada. O perfil é comum ao cliente de computador. |
| webos | [Integração LG](https://github.com/jellyfin/jellyfin-webos/blob/407a1307bf6bf19041674ea7ee1fbbc2fb33577c/frontend/js/webOS.js) com o gerador do Jellyfin Web, web0sVersion 6, modo TV, sem informação adicional de HDR. |
| tizen | [Integração Samsung](https://github.com/jellyfin/jellyfin-tizen/blob/ca9421dc7040f00fe558a1de7836a64cbbe11974/tizen.js) com o gerador do Jellyfin Web, tizenVersion 6, modo TV, sem API física do painel. |
| safari | Gerador do Jellyfin Web com iOS e Safari 17. É o leitor Web. Os dois perfis nativos do Jellyfin iOS têm ensaios separados. |

As três simulações Web executaram o [gerador oficial 12.4](https://github.com/jellyfin/jellyfin-web/blob/0a580ce8df89282dfd120b6d5efb8e106da23bd5/src/scripts/browserDeviceProfile.js) com duas saídas de áudio, suporte de pistas de texto e de canvas, áudio AAC, AVC e HLS, sem forçar a gravação da legenda na imagem. Foram usados enableMkvProgressive desligado e enableSsaRender ligado. As capacidades reais são determinadas pelo navegador e pelo dispositivo durante a sessão. Os perfis de teste ficam fora do servidor instalado.
