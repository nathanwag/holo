# Mapa de verificação do Holo

Fonte mantida para verificar o comportamento que o usuário vê. Leia este
índice antes de dirigir o app e use o arquivo da feature como roteiro. `$V` é
`.claude/skills/verify-habit-idle/verify.sh` (Git Bash, raiz do repo).

## Pré-condições de base

- Instância própria deste run: `sh $V launch --demo` (ou sem `--demo`, quando
  o roteiro pede banco vazio) e `sh $V doctor` termina em `SAUDÁVEL`.
- `. ./.verify/current` no shell para ter `$URL` e `$EVIDENCE`.
- Nunca dirija uma instância que este run não subiu, nem a do servidor.

## Convenções

- Cada roteiro parte do seed que ele declara. Roteiro que muda o banco não
  precisa desfazer: o banco é descartável; para repetir, `stop` + `launch`.
- Prefira papel + nome acessível (`find role button --name ...`), rótulos
  (`find label`) e rotas em hash. Seletor CSS só para ler atributo
  (`get attr '[data-id=...]' aria-pressed`).
- Re-snapshot depois de toda navegação; as telas são recriadas a cada ação.

## Prova e relatório

- Antes e depois: `sh $V snap <feature>/<passo>` e `sh $V shot <feature>/<passo>`.
- Efeito gravado: `sh $V api backup` (hábitos, `checks` com hora, `pulls`) ou
  `sh $V api state` (coleção e viradas não vistas), salvo em `$EVIDENCE/<feature>/`.
- Registre feature e porta de entrada usada em cada prova.
- Caminho que não deu para alcançar: diga o comando tentado e a pré-condição
  que faltou. Não declare verificada uma entrada que você não usou.

## Contrato de cada arquivo

H1 com o nome e um parágrafo do que o usuário vê; depois exatamente quatro H2
nesta ordem: `Sub-features`, `How to get to it (user POV)`,
`Driving it with agent-browser` (começa com `Preconditions:`; cada passo
junta ação do usuário, comando exato e resultado observável) e `Gotchas`.
Sem detalhe de implementação além de pegadas estáveis.

## Features

- [Hoje](./hoje.md): marcar e desmarcar hábito, vitrine da Pokédex, diários e semanais.
- [Virada](./virada.md): cartas ganhas (abrir no toque) e perdidas desde a última abertura e `Guardar na coleção`.
- [Coleção](./album.md): Pokédex, últimas cartas, sets e um set inteiro.
- [Hábitos](./habitos.md): criar, ver, editar, arquivar e apagar hábito.
- [Recomeçar a coleção](./recomecar.md): Ajustes zera as cartas e mantém os hábitos.

Ainda sem roteiro (acrescente quando mexer nelas): virada do dia e
exportar/importar backup em Ajustes.
