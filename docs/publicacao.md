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
Portal gratuito para consultar andamento de processo pelo número CNJ em linguagem simples — backend Go, frontend React + TypeScript, dados públicos do DataJud/CNJ e TJBA/PJe.
```

Criar **público e vazio** (sem README, sem .gitignore, sem licença),
para subir os commits locais preservando o histórico.

## Rascunho de post do LinkedIn (não publicar sem aprovar)

Muita gente recebe o número do processo e não entende nada do que
aparece na consulta do tribunal. Montei um portal gratuito onde a
pessoa digita o número e vê o andamento em linguagem simples: onde o
processo está, qual foi a última movimentação e o que aqueles termos
querem dizer.

Por baixo: backend em Go, frontend em React + TypeScript, dados
públicos do DataJud/CNJ e, para a Bahia, da consulta pública do
TJBA/PJe. Sem cadastro, sem guardar o número consultado e com aviso
honesto quando a base nacional está atrasada.

É código aberto: se quiser contribuir ou sugerir melhoria, o
repositório está aqui: [link]

## Checklist de publicação (quando aprovar)

1. Natã cria o repo vazio e libera o acesso.
2. Push dos commits locais + conferir CI verde no GitHub.
3. Front no Cloudflare Pages (`web/`, `npm run build`, saída `dist`,
   `VITE_API_URL` da API).
4. Back: Oracle Always Free (São Paulo) ou Render Free — ver
   `hospedagem-gratuita.md`. Definir `ALLOWED_ORIGINS` do front.
5. Testar a consulta ao vivo de rede brasileira (DataJud e TJBA).
6. Só então publicar o post, com o link real.
