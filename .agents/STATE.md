# Estado

Atualizado: 2026-12-10 por Claude Code

## Em andamento
Redirecionar o Rasko (grilling com o usuário). Ele enjoou do visual e acha que
o jogo de torre tem função demais e tira o foco dos hábitos. Quer repaginar
tudo: continuar gamificado, mas simples e só visual.

Decidido até agora (10/12/2026):
- Nenhuma decisão de jogo: o jogo só reflete os hábitos.
- Falhar tem consequência visível (perde algo) e quebra a sequência.
- Telas: Hoje (hábitos + o jogo num bloco), Hábitos (gerenciar) e Ajustes.
- Hábitos sem esforço: todo hábito vale igual.
- Metáfora: cartas estilo TCG, com cartas de Pokémon de verdade (o usuário prefere
  a criar criaturas próprias). Fonte de dados/imagens em pesquisa (pokemontcg.io,
  TCGdex, dumps no GitHub). App é pessoal e privado: não publicar com essas imagens.
- Dia completo (todos os hábitos diários) dá um pacote de 1 carta aleatória,
  com peso por raridade (comum sai muito). Semana completa (semanais na meta)
  dá 1 carta com chance maior de rara. Sem marcos de sequência.
- Coleção: todos os sets e cartas do TCGdex (dados MIT; imagens com copyright,
  app só privado). Cartas em pt-BR quando houver, senão inglês.
- Falhar (dia incompleto ou meta semanal não batida): perde uma carta da coleção,
  sorteio sem pesos (o usuário quer que demore) e a sequência zera.
- Ganho e perda são resolvidos na virada (do dia / da semana) e aparecem juntos
  quando o usuário abre o app.
- Progresso: Pokédex (espécies com alguma carta, de 1025) como meta principal e
  álbum por set para folhear.
- Imagens: só o catálogo JSON fica no app; a imagem de uma carta é baixada do
  TCGdex quando ela é ganha e guardada no servidor.
- Repetidas: 3 repetidas viram um pacote novo.
- Histórico antigo não dá cartas: a coleção começa vazia quando a versão nova entrar.
- Hábitos semanais não entram no dia: contam na meta da semana, que dá um pacote
  diferente do diário.
- O jogo de torre sai inteiro: motor, telas e tabela de eventos (o git guarda).
- Sprites/pixel art: ainda não decidido ("calma").

## Próximo passo
Continuar o grilling (onde o jogo vive: em cada hábito ou numa coleção única;
o que se perde ao falhar; descartar o motor da torre). Depois protótipos
visuais (skill `prototipo-visual`). Nada de código antes do usuário confirmar.

## Sobras antigas (antes do redirecionamento)
- Formulário oferece 1–6x/semana e o servidor aceita 1–7: decidir se oferece 7x.
