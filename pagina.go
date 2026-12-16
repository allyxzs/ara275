package main

// Página do ARA 275: grafite/ciano, áreas em pílulas filtráveis.
const pagina = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 275 · Profissões em Rede</title>
<style>
:root{--fundo:#0c0f12;--vidro:rgba(28,34,41,.72);--borda:rgba(120,150,165,.24);
--texto:#eef6f8;--suave:#8fa3ad;--ciano:#22d3ee;--grafite:#1c2229}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:var(--texto);
background:radial-gradient(880px 460px at 92% -12%,#0b3a46 0,transparent 60%),
radial-gradient(620px 380px at -8% 112%,#16202a 0,transparent 55%),var(--fundo);min-height:100vh}
header{display:flex;justify-content:space-between;align-items:center;padding:22px 34px;flex-wrap:wrap;gap:14px}
h1{margin:0;font-size:30px;letter-spacing:-.5px}h1 span{color:var(--ciano)}
.sub{color:var(--suave);margin-top:4px}
nav{display:flex;gap:8px}nav button{background:var(--vidro);color:var(--suave);border:1px solid var(--borda);
padding:9px 18px;border-radius:999px;cursor:pointer;font-size:14px}
nav button.ativo{background:var(--ciano);color:#04222b;font-weight:700;border-color:var(--ciano)}
main{display:grid;grid-template-columns:1.5fr 1fr;gap:20px;padding:6px 34px 34px}
@media(max-width:900px){main{grid-template-columns:1fr}}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:24px;padding:22px;
backdrop-filter:blur(14px);box-shadow:0 18px 50px rgba(0,0,0,.5)}
.numeros{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;margin-bottom:16px}
.numero b{font-size:44px;display:block;line-height:1}.numero small{color:var(--suave)}
.numero:nth-child(2) b{color:var(--ciano)}
.areas{display:flex;gap:8px;flex-wrap:wrap;margin:8px 0 16px}
.area{background:var(--grafite);color:var(--suave);border:1px solid var(--borda);
padding:8px 16px;border-radius:999px;cursor:pointer;font-size:14px}
.area.ativa{background:rgba(34,211,238,.16);color:var(--ciano);border-color:var(--ciano);font-weight:700}
.linha{display:flex;justify-content:space-between;gap:10px;padding:11px 0;border-bottom:1px dashed var(--borda)}
.pontos{color:var(--ciano);font-weight:800;font-size:20px;white-space:nowrap}
.pilula{display:inline-block;background:rgba(34,211,238,.1);color:var(--ciano);
border:1px solid rgba(34,211,238,.35);border-radius:999px;padding:2px 10px;font-size:12px;margin:2px 2px 0 0}
textarea{width:100%;min-height:120px;background:rgba(6,10,13,.8);color:var(--texto);
border:1px solid var(--borda);border-radius:16px;padding:12px;font-family:ui-monospace,monospace;font-size:12px}
button.acao{background:linear-gradient(90deg,var(--ciano),#0ea5c6);color:#04222b;border:0;font-weight:800;
padding:12px 22px;border-radius:999px;cursor:pointer;margin-top:12px}
pre{white-space:pre-wrap;color:var(--suave);font-size:12px;max-height:280px;overflow:auto}
.rodape{color:var(--suave);padding:0 34px 26px;font-size:13px}
</style></head><body>
<header><div><h1>ARA 275 · Profissões <span>em Rede</span></h1>
<div class="sub">Comunidades de prática por área — casos e mentorias, tudo local.</div></div>
<nav><button class="ativo">Comunidades</button><button>Casos</button><button>Mentorias</button></nav></header>
<main>
<section class="cartao">
<div class="numeros">
<div class="numero"><b id="n-prof">9</b><small>profissionais fictícios</small></div>
<div class="numero"><b id="n-areas">4</b><small>comunidades de prática</small></div>
<div class="numero"><b id="n-casos">–</b><small>casos abertos</small></div></div>
<div class="areas" id="areas"></div>
<div id="comunidade"></div>
<h2>Mentorias sugeridas</h2><div id="mentorias"></div>
</section>
<section class="cartao"><h2>Casos abertos</h2><div id="casos"></div>
<h2>Sua rede</h2>
<p class="sub">Cole um JSON <code>{"profissionais":[...]}</code> com nome, área,
especialidades, anos, oferece/busca mentoria e casos. Segredos mascarados.</p>
<textarea id="entrada">{"profissionais":[{"nome":"Ana","area":"Saúde","especialidades":["triagem"],"anos":12,"oferece_mentoria":true},{"nome":"Bruno","area":"Saúde","especialidades":["triagem"],"anos":2,"busca_mentoria":true,"casos":[{"titulo":"Fila da triagem","tema":"triagem"}]}]}</textarea>
<button class="acao" id="analisar">Montar a rede</button><pre id="saida"></pre></section>
</main>
<p class="rodape">127.0.0.1:2750 · simulação local rotulada · nenhum contato externo é feito pela ferramenta.</p>
<script>
let dados=null, areaAtiva=null;
function pilulas(itens){return itens.map(function(i){return '<span class="pilula">'+i+'</span>';}).join("");}
function mostrarComunidade(){
 const c=dados.comunidades.find(function(x){return x.area===areaAtiva;});
 document.getElementById("comunidade").innerHTML=
  '<div class="linha"><div><b>'+c.area+'</b><br><span class="sub">'+c.nomes.join(", ")+'</span><br>'+
  pilulas([c.mentores+" mentores", c.buscam_mentoria+" buscando",
           c.casos_abertos+" casos abertos", c.casos_resolvidos+" resolvidos"])+
  '</div><div class="pontos">'+c.membros+'</div></div>';
 document.querySelectorAll(".area").forEach(function(b){
  b.classList.toggle("ativa", b.dataset.area===areaAtiva);});
}
fetch("/api/demo").then(function(r){return r.json();}).then(function(d){
 dados=d; areaAtiva=d.comunidades[0].area;
 document.getElementById("n-prof").textContent=d.total_profissionais;
 document.getElementById("n-areas").textContent=d.total_areas;
 document.getElementById("n-casos").textContent=d.casos_abertos.length;
 document.getElementById("areas").innerHTML=d.comunidades.map(function(c){
  return '<button class="area" data-area="'+c.area+'">'+c.area+" · "+c.membros+"</button>";}).join("");
 document.querySelectorAll(".area").forEach(function(b){
  b.onclick=function(){areaAtiva=b.dataset.area;mostrarComunidade();};});
 mostrarComunidade();
 document.getElementById("mentorias").innerHTML=d.mentorias.slice(0,5).map(function(m){
  return '<div class="linha"><div><b>'+m.mentor+" → "+m.aprendiz+'</b><br><span class="sub">'+
   m.area+" · "+m.anos_mentor+" × "+m.anos_aprendiz+' anos</span><br>'+
   pilulas(m.especialidades_em_comum)+'</div><div class="pontos">'+m.pontos+"</div></div>";}).join("");
 document.getElementById("casos").innerHTML=d.casos_abertos.slice(0,6).map(function(c){
  const ajuda=c.quem_pode_ajudar.length
   ? pilulas(c.quem_pode_ajudar.map(function(n){return n+" pode ajudar";}))
   : pilulas(["sem especialista na rede"]);
  return '<div class="linha"><div><b>'+c.titulo+'</b><br><span class="sub">'+
   c.quem_pediu+" · "+c.area+"</span><br>"+ajuda+"</div></div>";}).join("");
});
document.getElementById("analisar").onclick=async function(){
 const saida=document.getElementById("saida");
 try{const r=await fetch("/api/rede",{method:"POST",headers:{"Content-Type":"application/json"},
  body:document.getElementById("entrada").value});
  saida.textContent=JSON.stringify(await r.json(),null,2);}
 catch(e){saida.textContent="erro: "+e;}};
</script></body></html>
`
