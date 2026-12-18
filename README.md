# Cortador de áudio MP4 → MP3

Um editor simples para tirar o áudio de clipes de vídeo `.mp4`, cortar só o pedaço que interessa e salvar em `.mp3`.

Ele foi feito para clipes gravados com **duas faixas de áudio**: uma com o som do computador e a voz das pessoas na chamada, e outra com o microfone. O editor separa as faixas, mostra cada uma na tela e deixa você escolher o que vai para o MP3.

![Editor com as duas faixas de áudio, cada uma com o seu corte](docs/screenshot.png)

## O que ele faz

- **Abre clipes MP4** com uma ou mais faixas de áudio. Basta arrastar o arquivo para a janela.
- **Lista os vídeos de uma pasta** numa árvore à esquerda (só no programa do Windows). Os vídeos mais recentes aparecem primeiro e as subpastas abrem com um clique.
- **Salva numa pasta de saída padrão** (só no programa do Windows). O MP3 vai direto para essa pasta, sem perguntar nada. Se já existir um arquivo com o mesmo nome, o novo ganha "(2)", "(3)" e assim por diante. Para escolher outro lugar só uma vez, use **Salvar como…**.
- **Mostra a prévia do vídeo** acima das faixas, sem som. Ela acompanha o cursor e as bordas do corte enquanto você arrasta. A barrinha embaixo do vídeo muda o tamanho dele, e dois cliques no vídeo abrem a tela cheia. Para esconder, desmarque **Vídeo**.
- **Mostra cada faixa separada**, com a sua própria forma de onda.
- **Corta cada faixa de forma independente.** Arraste em qualquer lugar da faixa para fazer uma nova seleção, inclusive dentro do trecho já selecionado. Para ajustar, arraste as bordas de início e fim, como na linha do tempo de um editor de vídeo. Se marcar **Sincronizar cortes**, o corte de uma faixa vale para todas.
- **Exclui um trecho e junta as pontas.** Selecione o pedaço que não quer e aperte `Delete` ou clique em **Excluir trecho e juntar**. O resto da faixa se junta, com um fade de 5 ms na emenda para não dar estalo. Com **Sincronizar cortes** ligado, o trecho sai de todas as faixas. `Ctrl+Z` desfaz.
- **Move as faixas na linha do tempo.** Arraste a barra no topo do bloco, ou segure `Alt` e arraste em qualquer lugar da faixa. Também dá para digitar a posição exata em segundos.
- **Muda o ganho de cada faixa** sem limite máximo. Você digita o valor em % ou em dB, e os dois campos ficam sempre iguais. O controle deslizante vai de −30 a +40 dB, mas digitando dá para passar disso. Também tem um botão para normalizar a mistura em −1 dB, e o editor avisa quando o volume vai distorcer.
- **Muda a velocidade de cada faixa** de 0,25x a 4x. Nesta versão, o tom muda junto com a velocidade.
- **Tem fade in e fade out** em milissegundos, para o corte não dar estalo.
- **Toca a prévia** do trecho, com opção de repetir, e também toca a partir do cursor.
- **Exporta em MP3** de 128, 192 ou 320 kbps. O arquivo final mistura as faixas ligadas, e cada faixa entra só dentro do seu corte. Todas as faixas já vêm ligadas; desmarque uma para deixá-la fora do MP3.
- **Funciona sem internet.** O vídeo nunca sai do seu computador.

## Como usar

### No navegador (mais simples)

1. Abra o arquivo `index.html` no Chrome ou no Edge.
2. Arraste um `.mp4` para a página.
3. Clique numa faixa para escolhê-la. Arraste as bordas verdes para cortar e ajuste o ganho e a velocidade no painel **Faixas e ganho**.
4. Clique em **Exportar .mp3**.

### Como programa do Windows

O repositório não traz o executável: você mesmo o gera a partir do código. Os passos estão em [Compilar](#compilar). Depois, é só dar dois cliques no `CortadorAudio.exe` e usar o editor do mesmo jeito. A diferença é que ele abre em janela própria e, na hora de exportar, mostra a janela "Salvar como" do Windows.

- O programa usa o Microsoft Edge WebView2, que já vem no Windows 10 e 11. Se faltar, [instale o WebView2](https://go.microsoft.com/fwlink/p/?LinkId=2124703).
- Na primeira vez, o programa usa as pastas padrão definidas no início de `server.go` (`defaultVideoDir` e `defaultOutDir`). Você troca as duas pelos botões **Trocar pasta** e **Trocar pasta de saída**. A escolha fica salva em `%APPDATA%\CortadorAudio\config.json`.
- O executável gerado não tem assinatura digital. Se o Windows mostrar "O Windows protegeu o computador", clique em **Mais informações** e depois em **Executar assim mesmo**.

### Atalhos

| Tecla | Ação |
|---|---|
| `Espaço` | Ouvir ou parar o trecho |
| `Delete` | Excluir o trecho selecionado e juntar as pontas |
| `Ctrl+Z` | Desfazer a última exclusão |
| `I` / `O` | Marcar o início ou o fim do corte na posição do cursor |
| `←` / `→` | Mover o cursor 10 ms (com `Shift`, 100 ms) |
| Roda do mouse | Zoom na forma de onda (com `Shift`, desloca) |

## Como funciona

O editor é uma página HTML com JavaScript puro, sem framework. O executável é um programa pequeno em Go que abre essa página numa janela do Windows.

- As faixas de áudio são separadas com [mp4box.js](https://github.com/gpac/mp4box.js) e decodificadas com a API WebCodecs (`AudioDecoder`) do navegador. Se a WebCodecs não estiver disponível, o editor usa o `decodeAudioData`, que só lê a primeira faixa.
- A mistura, os cortes, o ganho, a velocidade e os fades são calculados direto nas amostras, em `Float32Array`.
- O MP3 é gerado no próprio computador com [lamejs](https://github.com/zhuker/lamejs).
- O executável usa [go-webview2](https://github.com/jchv/go-webview2). Ele serve a página embutida em `127.0.0.1`, protegida por um token aleatório. Também lista as pastas, entrega os vídeos com suporte a Range (para a prévia carregar aos poucos), salva os MP3 e abre as janelas nativas de pasta e de "Salvar como".
- O cursor da linha do tempo é um elemento HTML movido com `transform`. Assim, a forma de onda não é redesenhada a cada quadro e a prévia do vídeo roda sem travar.

```
.
├── server.go                   # servidor local: editor, lista de pastas, vídeos, salvar MP3, configuração
├── main_windows.go             # janela Windows (WebView2) + janelas nativas de pasta e "Salvar como"
├── main_other.go               # fora do Windows: só sobe o servidor e mostra o endereço (para testar)
├── index.html                  # o editor inteiro (HTML, CSS, JS e bibliotecas embutidas)
├── icon.png                    # ícone do programa
├── rsrc_windows_amd64.syso     # ícone e manifesto compilados (gerado pelo go-winres)
├── go.mod / go.sum
└── docs/screenshot.png
```

## Compilar

Você precisa do [Go](https://go.dev/dl/) 1.24 ou mais novo. A compilação funciona no Windows, no Linux e no macOS.

```bash
# no Windows (PowerShell)
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -trimpath -ldflags "-H windowsgui -s -w" -o CortadorAudio.exe .

# no Linux ou macOS
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o CortadorAudio.exe .
```

Para trocar o ícone, gere de novo o `rsrc_windows_amd64.syso`:

```bash
go run github.com/tc-hib/go-winres@v0.3.3 simply --icon icon.png --manifest gui --arch amd64
```

## Volume: o que você ouve é o que vai para o MP3

A prévia e a exportação usam exatamente o mesmo cálculo: ganho de cada faixa, cortes, posição, velocidade e fades. O MP3 sai com o mesmo volume que você ouviu no editor. Por exemplo, com 300% de ganho (+9,5 dB), um áudio com pico de −20,8 dB vira um MP3 com pico em torno de −11,5 dB.

Se o MP3 parecer mais baixo ou mais alto do que no editor, verifique:

- **O player ou o soundboard.** O soundboard do Discord tem um volume próprio para cada som, e alguns players igualam o volume das músicas sozinhos.
- **O teto digital.** Nenhum arquivo passa de 0 dB. Num áudio que já é alto, aumentar o ganho além desse ponto não deixa o som mais alto, só distorce. Isso acontece na prévia e no MP3 do mesmo jeito. Quando a forma de onda fica vermelha e o medidor diz "vai distorcer", é isso. Use **Normalizar mistura** para chegar no volume máximo sem distorção.
- **O arquivo certo.** O programa nunca sobrescreve um MP3. Se o nome já existe, o novo arquivo ganha "(2)", "(3)" e assim por diante. Na hora de comparar, abra o arquivo mais recente, cujo caminho aparece embaixo do botão de exportar.

## Limitações conhecidas

- A velocidade muda o tom do som, como num toca-discos. Ainda não existe a opção de manter o tom.
- As faixas precisam ter a mesma taxa de amostragem. As que forem diferentes da primeira são ignoradas.
- Os codecs aceitos são os que o WebView2 ou o navegador decodificam. AAC, o padrão de quase todo MP4, funciona.

## Créditos e licenças de terceiros

- [mp4box.js](https://github.com/gpac/mp4box.js): BSD-3-Clause
- [lamejs](https://github.com/zhuker/lamejs): LGPL-3.0
- [go-webview2](https://github.com/jchv/go-webview2): MIT
