// Interface-objeto: muralha medieval de pedra ao entardecer — duas
// torres com ameias, estandartes pendurados com a nota de cada fonte,
// tochas acesas, portão de madeira com grade e escudo da nota média.
// Ao lado, o pergaminho da vigia lista brechas e correções. Sem CDN,
// sem fontes externas: só CSS/JS embutidos.
package main

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 460 Muralha — nenhuma brecha sem vigia</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif;
    background: linear-gradient(#232a42 0%, #3a3a55 42%, #6b4a3f 78%, #2a2019 100%);
    color:#2e2418; min-height:100vh; }
  header { text-align:center; padding:18px 12px 4px; color:#f0e6cf; }
  header h1 { margin:0; font-size:34px; letter-spacing:2px; text-shadow:0 2px 0 #141926; }
  header p { margin:4px 0 0; font-style:italic; color:#d8c9a3; }
  .placa { display:inline-block; background:linear-gradient(#6d4c2f,#54391f);
    border:3px solid #3a2812; border-radius:6px; padding:10px 34px;
    box-shadow:0 4px 10px rgba(0,0,0,.45), inset 0 0 0 2px #8a653c; }
  main { display:flex; gap:18px; max-width:1240px; margin:14px auto 26px;
    padding:0 16px; align-items:flex-start; flex-wrap:wrap; }
  /* ---------- a muralha ---------- */
  .cena { flex:1 1 560px; position:relative; min-height:560px; }
  .lua { position:absolute; top:6px; right:34px; width:52px; height:52px;
    border-radius:50%; background:#e8dcc0; box-shadow:0 0 26px 6px rgba(232,220,192,.35); }
  .lua::after { content:""; position:absolute; top:-4px; left:-12px; width:46px;
    height:46px; border-radius:50%; background:#2c3350; }
  .pedra { background-color:#8d8577;
    background-image:
      repeating-linear-gradient(0deg, transparent 0 26px, rgba(60,52,42,.55) 26px 29px),
      repeating-linear-gradient(90deg, transparent 0 62px, rgba(60,52,42,.45) 62px 65px),
      repeating-linear-gradient(90deg, transparent 0 62px, rgba(60,52,42,.45) 62px 65px);
    background-position:0 0, 0 0, 32px 29px; background-size:100% 29px, 65px 58px, 65px 58px; }
  .ameias { height:26px;
    background:repeating-linear-gradient(90deg,#8d8577 0 30px,transparent 30px 52px);
    filter:drop-shadow(0 2px 0 rgba(60,52,42,.6)); }
  .torre { position:absolute; bottom:64px; width:132px; border:3px solid #5d564a;
    border-bottom:none; box-shadow:inset -14px 0 22px rgba(0,0,0,.28), inset 10px 0 18px rgba(255,255,255,.10); }
  .torre.esq { left:0; height:392px; } .torre.dir { right:0; height:392px; }
  .torre .ameias { position:absolute; top:-26px; left:-3px; right:-3px; }
  .janela { width:24px; height:44px; margin:44px auto 0; border-radius:12px 12px 3px 3px;
    background:radial-gradient(circle at 50% 65%, #ffd873, #e08a1e 70%, #8a4d08);
    border:3px solid #4a4236; box-shadow:0 0 18px 4px rgba(242,193,78,.45); }
  .muro { position:absolute; left:118px; right:118px; bottom:64px; height:292px;
    border:3px solid #5d564a; border-bottom:none;
    box-shadow:inset 0 -30px 34px rgba(0,0,0,.30); }
  .muro .ameias { position:absolute; top:-26px; left:-3px; right:-3px; }
  .chao { position:absolute; left:-16px; right:-16px; bottom:0; height:64px;
    background:linear-gradient(#3d4a2c,#232d18); border-top:4px solid #55663c; }
  .caminho { position:absolute; bottom:0; left:50%; transform:translateX(-50%);
    width:150px; height:64px; background:linear-gradient(#9a8a6d,#77664c);
    clip-path:polygon(38% 0,62% 0,100% 100%,0 100%); }
  /* estandartes das fontes */
  .estandartes { position:absolute; top:16px; left:0; right:0; display:flex;
    justify-content:center; gap:26px; padding:0 8px; }
  .estandarte { width:104px; text-align:center; color:#f7efdb; padding:10px 6px 22px;
    clip-path:polygon(0 0,100% 0,100% 100%,50% 84%,0 100%);
    box-shadow:0 4px 8px rgba(0,0,0,.4); border-top:5px solid #3a3128; }
  .estandarte .nota { font-size:30px; font-weight:bold; display:block; }
  .estandarte .nome { font-size:11px; display:block; word-break:break-all; }
  .estandarte .conceito { font-size:11px; font-style:italic; display:block; }
  .ruim { background:linear-gradient(#a03a28,#7c2818); }
  .meio { background:linear-gradient(#c98a2d,#9c6414); }
  .bom  { background:linear-gradient(#3e7d4e,#2b5a38); }
  /* portão + escudo */
  .portao { position:absolute; bottom:0; left:50%; transform:translateX(-50%);
    width:150px; height:196px; border-radius:75px 75px 0 0; overflow:hidden;
    border:5px solid #4a4236; border-bottom:none;
    background:repeating-linear-gradient(90deg,#5d3f22 0 26px,#4c3319 26px 30px); }
  .grade { position:absolute; inset:0;
    background:repeating-linear-gradient(90deg,transparent 0 16px,rgba(28,28,32,.85) 16px 21px),
               repeating-linear-gradient(0deg,transparent 0 30px,rgba(28,28,32,.85) 30px 35px); }
  .escudo { position:absolute; bottom:206px; left:50%; transform:translateX(-50%);
    width:118px; padding:12px 4px 26px; text-align:center; color:#f7efdb;
    background:linear-gradient(#31427e,#1f2c56);
    clip-path:polygon(0 0,100% 0,100% 62%,50% 100%,0 62%);
    border-top:5px solid #c9a227; }
  .escudo .media { font-size:32px; font-weight:bold; display:block; }
  .escudo .conceito { font-size:13px; font-style:italic; }
  .tocha { position:absolute; bottom:238px; width:10px; height:44px;
    background:linear-gradient(#6d4c2f,#3a2812); border-radius:3px; }
  .tocha.esq { left:calc(50% - 128px); } .tocha.dir { right:calc(50% - 128px); }
  .chama { position:absolute; top:-26px; left:50%; width:20px; height:30px;
    transform:translateX(-50%); border-radius:50% 50% 50% 50%/62% 62% 38% 38%;
    background:radial-gradient(circle at 50% 78%, #fff3b0, #f2a71b 55%, #c7510f);
    box-shadow:0 0 22px 8px rgba(242,167,27,.5); animation:tremula .5s infinite alternate ease-in-out; }
  @keyframes tremula { from { transform:translateX(-50%) scale(1) rotate(-2deg); }
                       to   { transform:translateX(-52%) scale(1.12,1.2) rotate(2deg); } }
  /* ---------- pergaminho da vigia ---------- */
  .pergaminho { flex:1 1 420px; max-width:560px; padding:20px 24px 24px;
    background:linear-gradient(#f3e7c8,#e9d9ae); border-radius:4px;
    box-shadow:0 8px 22px rgba(0,0,0,.5), inset 0 0 44px rgba(150,110,50,.35);
    border:1px solid #c9b078; }
  .pergaminho h2 { margin:0 0 2px; font-size:21px; }
  .pergaminho .veredito { font-style:italic; margin:6px 0 12px; }
  .resumo { display:flex; gap:8px; flex-wrap:wrap; margin-bottom:12px; }
  .selo { border:2px solid #8a653c; border-radius:20px; padding:2px 12px;
    font-size:13px; background:rgba(255,252,240,.6); }
  .selo.critica { border-color:#a03a28; color:#7c2818; font-weight:bold; }
  h3.fonte { margin:16px 0 6px; font-size:16px; border-bottom:2px solid #c9b078;
    padding-bottom:3px; }
  ul { margin:6px 0; padding-left:20px; }
  li { margin:7px 0; font-size:14px; line-height:1.35; }
  li .sev { font-variant:small-caps; font-weight:bold; }
  .sev.critica { color:#8c1d0d; } .sev.alta { color:#b3402e; }
  .sev.media { color:#9c6414; } .sev.baixa { color:#6b5a33; }
  li .evidencia, li .correcao { display:block; font-size:13px; color:#5d4a2a; }
  li.acerto { color:#2b5a38; list-style:"✓ "; }
  .controles { margin-top:18px; border-top:2px dashed #c9b078; padding-top:14px; }
  label { font-size:13px; font-weight:bold; display:block; margin:10px 0 4px; }
  textarea, input[type=text] { width:100%; font-family:ui-monospace,Menlo,Consolas,monospace;
    font-size:12.5px; padding:8px; border:2px solid #b39b62; border-radius:4px;
    background:#fffaf0; color:#2e2418; }
  textarea { height:104px; resize:vertical; }
  button { font-family:inherit; font-size:14px; cursor:pointer; margin:8px 6px 0 0;
    padding:8px 16px; border-radius:4px; border:2px solid #3a2812; color:#f7efdb;
    background:linear-gradient(#6d4c2f,#54391f); box-shadow:0 3px 0 #3a2812; }
  button:active { transform:translateY(2px); box-shadow:0 1px 0 #3a2812; }
  .erro { color:#8c1d0d; font-weight:bold; }
  footer { text-align:center; color:#d8c9a3; font-size:13px; padding:0 12px 22px; }
  @media (max-width:760px){ .torre{width:84px} .muro{left:74px;right:74px} }
</style>
</head>
<body>
<header>
  <div class="placa">
    <h1>🏰 ARA 460 · MURALHA</h1>
    <p>“Nenhuma brecha sem vigia.” — CORS e headers de segurança, só do seu disco</p>
  </div>
</header>
<main>
  <section class="cena" aria-label="Muralha medieval com torres, ameias e estandartes">
    <div class="lua"></div>
    <div class="torre esq pedra"><div class="ameias"></div><div class="janela"></div></div>
    <div class="torre dir pedra"><div class="ameias"></div><div class="janela"></div></div>
    <div class="muro pedra">
      <div class="ameias"></div>
      <div class="estandartes" id="estandartes"></div>
      <div class="escudo"><span class="media" id="media">–</span>
        <span class="conceito" id="conceito">aguardando a vigia…</span></div>
      <div class="tocha esq"><div class="chama"></div></div>
      <div class="tocha dir"><div class="chama"></div></div>
      <div class="portao"><div class="grade"></div></div>
    </div>
    <div class="chao"><div class="caminho"></div></div>
  </section>

  <section class="pergaminho" aria-label="Registro da vigia">
    <h2>📜 Registro da vigia</h2>
    <p class="veredito" id="veredito">Consultando o castelo-exemplo…</p>
    <div class="resumo" id="resumo"></div>
    <div id="fontes"></div>
    <div class="controles">
      <button id="btn-demo" type="button">🏰 Demo do castelo</button>
      <label for="nome">Nome da fonte colada</label>
      <input type="text" id="nome" value="resposta-colada.http">
      <label for="conteudo">Cole uma resposta salva ou config (nada sai da máquina)</label>
      <textarea id="conteudo" spellcheck="false">HTTP/1.1 200 OK
Access-Control-Allow-Origin: *
Access-Control-Allow-Credentials: true
Server: nginx/1.25.3</textarea>
      <button id="btn-auditar" type="button">🔭 Auditar texto colado</button>
      <label for="caminho">Ou audite uma pasta local</label>
      <input type="text" id="caminho" placeholder="/home/voce/projeto">
      <button id="btn-scan" type="button">🛡️ Auditar pasta</button>
      <p class="erro" id="erro"></p>
    </div>
  </section>
</main>
<footer>100% local: o Muralha lê configs e respostas salvas do disco e nunca faz
requisição de rede. Servindo só em 127.0.0.1:4600.</footer>
<script>
"use strict";
const $ = id => document.getElementById(id);
function classe(nota){ return nota >= 75 ? "bom" : (nota >= 50 ? "meio" : "ruim"); }
function esc(s){ const d=document.createElement("div"); d.textContent=String(s); return d.innerHTML; }
function fmt(v){ return v.toFixed(1).replace(".", ","); }
function mostrar(rel){
  $("erro").textContent = "";
  $("media").textContent = fmt(rel.nota);
  $("conceito").textContent = rel.conceito;
  $("veredito").textContent = rel.veredito;
  $("resumo").innerHTML =
    '<span class="selo">' + rel.fontes.length + ' fonte(s)</span>' +
    '<span class="selo">' + rel.achados + ' achados</span>' +
    '<span class="selo critica">' + rel.criticos + ' crítico(s)</span>' +
    '<span class="selo">' + rel.altos + ' altos</span>' +
    '<span class="selo">' + rel.medios + ' médios</span>' +
    '<span class="selo">' + rel.baixos + ' baixos</span>' +
    '<span class="selo">sem rede ✓</span>';
  $("estandartes").innerHTML = rel.fontes.slice(0,4).map(f =>
    '<div class="estandarte ' + classe(f.nota) + '"><span class="nota">' + f.nota +
    '</span><span class="nome">' + esc(f.nome) + '</span>' +
    '<span class="conceito">' + esc(f.conceito) + '</span></div>').join("");
  $("fontes").innerHTML = rel.fontes.map(f => {
    const brechas = f.achados.map(a =>
      '<li><span class="sev ' + a.severidade + '">' + a.severidade + ' −' + a.desconto +
      '</span> ' + esc(a.titulo) +
      '<span class="evidencia">evidência: ' + esc(a.evidencia) + '</span>' +
      '<span class="correcao">correção: ' + esc(a.correcao) + '</span></li>').join("");
    const acertos = (f.acertos || []).map(a =>
      '<li class="acerto">' + esc(a) + '</li>').join("");
    return '<h3 class="fonte">' + esc(f.nome) + ' — ' + f.nota + '/100 · ' +
      esc(f.conceito) + ' <small>(' + esc(f.tipo) + ')</small></h3><ul>' +
      (brechas || '<li class="acerto">nenhuma brecha nesta pedra da muralha</li>') +
      acertos + '</ul>';
  }).join("");
}
async function chamar(url, opcoes){
  try {
    const r = await fetch(url, opcoes);
    const dados = await r.json();
    if (!r.ok) { $("erro").textContent = dados.erro || ("erro " + r.status); return; }
    mostrar(dados);
  } catch (e) { $("erro").textContent = "a vigia não respondeu: " + e.message; }
}
$("btn-demo").addEventListener("click", () => chamar("/api/demo"));
$("btn-auditar").addEventListener("click", () => chamar("/api/auditar", {
  method:"POST", headers:{"Content-Type":"application/json"},
  body: JSON.stringify({nome:$("nome").value, conteudo:$("conteudo").value})
}));
$("btn-scan").addEventListener("click", () =>
  chamar("/api/scan?path=" + encodeURIComponent($("caminho").value)));
chamar("/api/demo");
</script>
</body>
</html>
`
