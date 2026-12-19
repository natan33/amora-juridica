# Hospedagem gratuita — opções comparadas (pesquisa de 19/12/2026)

Nenhuma conta foi criada. Limites mudam; conferir antes de publicar.

## Front (React estático)

| Opção | Grátis | Limites | Pegadinha |
|---|---|---|---|
| **Cloudflare Pages** | Sim, sem cartão | Banda ilimitada, 500 builds/mês | Domínio raiz exige DNS na Cloudflare |
| GitHub Pages | Sim | 100 GB/mês | Proibido uso comercial/SaaS |
| Vercel Hobby | Sim | 100 GB/mês | Só uso pessoal/não-comercial |
| Netlify Free | Sim | 300 créditos/mês p/ tudo | Estourou, pausa todos os sites |

**Escolha: Cloudflare Pages** (`*.pages.dev` grátis, CDN boa no Brasil).
Build: `npm run build` em `web/`, saída `dist`, variável
`VITE_API_URL` apontando para a API.

## Back (Go em container)

| Opção | Grátis | Dorme? | Pegadinha |
|---|---|---|---|
| **Oracle Always Free** | VM ARM 2 OCPU/12 GB, 10 TB/mês, sem prazo | Não | Exige cartão p/ verificação; home region fixa (escolher São Paulo); capacidade ARM escassa; VM ociosa pode ser retomada |
| **Railway Free** | US$ 5/mês de uso, sem cartão (desde 04/12/2026); até 1 vCPU/0,5 GB por serviço | Sim, após alguns min sem tráfego (acorda na requisição) | Crédito não acumula; se acabar, para até o próximo ciclo. Dockerfile único serve front+API, sem precisar separar |
| **Render Free** | 512 MB, 750 h/mês | Sim, após 15 min (acorda em ~15 s–1 min) | Na prática pediu cartão p/ verificação (autorização de US$ 1) no cadastro em 19/12/2026, apesar de a página dizer que não precisa; sem região no Brasil (usar Virgínia) |
| Fly.io Free | US$ 5/mês de uso com cartão | Autostop | Passou de US$ 5, cobra; SP tem multiplicador |
| Cloud Run | Cota mensal grátis | Scale-to-zero | Exige billing; estourou, cobra sem teto |
| Railway | Trial + crédito pequeno | Sim | Sem domínio próprio no free |
| Koyeb | Não p/ novos usuários | — | Free fechado desde fev/2026 |

## Recomendação

1. **Principal:** Cloudflare Pages (front) + Oracle Always Free em
   São Paulo (back, Docker ARM — o Go compila para arm64 sem esforço).
   Único 100% grátis, sem dormir, servidor no Brasil.
2. **Plano B / lançar já sem cartão:** Railway Free com o
   Dockerfile único (front+API juntos, `PORT` já é respeitado).
   US$ 5/mês de uso sem cartão; dorme parado e acorda na
   requisição. Render Free fica como alternativa só se aceitar
   cadastrar cartão para verificação.
3. Domínio próprio é opcional: subdomínios grátis dos dois lados já
   funcionam; domínio `.com.br`/`.dev` é pago e fica para depois.

No back, lembrar de definir `ALLOWED_ORIGINS=https://<front>.pages.dev`
e `TRUST_PROXY=1` só se houver proxy próprio na frente.
