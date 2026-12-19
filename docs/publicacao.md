# Publicação — preparado, NÃO executado

Nada foi publicado: sem push, sem repo, sem deploy, sem post.
Depende do Natã criar o repo vazio e aprovar.

## Textos prontos para criar o repositório (copiar separados)

Nome do repositório:

```
portal-processos
```

Descrição:

```
Portal gratuito para economizar horas de quem trabalha no jurídico: andamento e publicação inteira do processo pelo número CNJ, ficha completa e conferência da planilha do escritório em lote — Go, React + TypeScript e RPA Python, só com dados públicos (DataJud/CNJ, DJEN e TJBA/PJe).
```

Criar **público e vazio** (sem README, sem .gitignore, sem licença),
para subir os commits locais preservando o histórico.

## Rascunho de post do LinkedIn (não publicar sem aprovar)

Quem trabalha no jurídico perde horas conferindo processo um por
um: entra no tribunal, lê a publicação inteira, compara com a
planilha do escritório. Montei um portal gratuito pra encurtar esse
caminho: digita o número e vê andamento em linguagem simples, ficha
completa (vara, comarca, partes, advogados) e a publicação inteira
do diário oficial. E dá pra importar a planilha do escritório —
ela fica só no seu navegador — conferir tudo em lote, ver onde
diverge da fonte pública e exportar de volta em Excel.

Por baixo: backend em Go, frontend em React + TypeScript e RPA em
Python com SeleniumBase para os portais públicos, usando só dados
públicos do DataJud/CNJ, do DJEN e, para a Bahia, da consulta
pública do TJBA/PJe. Sem cadastro e com aviso honesto quando a base
nacional está atrasada.

É código aberto: se quiser contribuir ou sugerir melhoria, o
repositório está aqui: [link]

## Checklist de publicação (quando aprovar)

1. Natã cria o repo vazio e libera o acesso.
2. Push dos commits locais + conferir CI verde no GitHub.
3. Front no Cloudflare Pages (`web/`, `npm run build`, saída `dist`,
   `VITE_API_URL` da API).
4. Back: Oracle Always Free (São Paulo) ou Render Free — ver
   `hospedagem-gratuita.md`. Definir `ALLOWED_ORIGINS` do front.
5. Testar a consulta ao vivo de rede brasileira (DataJud, DJEN e
   TJBA) e a importação com uma planilha fictícia/de teste.
6. Só então publicar o post, com o link real.
