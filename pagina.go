package main

// A UI-objeto: uma GALERIA DE ARTE — parede com molduras douradas,
// plaquetas de museu ao lado de cada obra, banco central de madeira e
// luz de spot. Trocar sistema/semente/paleta regenera a obra pela API
// local. HTML/CSS/JS inline, sem CDN e sem fonte externa.
const paginaGaleria = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 828 · Arte Generativa — galeria</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;background:#241a10;color:#3a2c1c}
.galeria{max-width:1020px;margin:0 auto;padding:0 16px 34px}
/* parede da galeria com spots de luz */
.parede{background:
 radial-gradient(ellipse 420px 240px at 50% 0%,rgba(255,238,190,.55),transparent 70%),
 radial-gradient(ellipse 300px 200px at 12% 0%,rgba(255,238,190,.35),transparent 70%),
 radial-gradient(ellipse 300px 200px at 88% 0%,rgba(255,238,190,.35),transparent 70%),
 linear-gradient(#efe7d6,#e3d7bd);
 border-left:14px solid #4a3520;border-right:14px solid #4a3520;padding:20px 26px 8px}
h1{margin:0;text-align:center;font-size:30px;font-weight:normal;letter-spacing:.05em}
h1 b{color:#8a6a2f}.sub{text-align:center;font-style:italic;color:#7a6440;margin:4px 0 16px}
.sala{display:flex;gap:22px;align-items:flex-start;justify-content:center}
/* moldura principal dourada */
.moldura{background:linear-gradient(135deg,#b08a3e,#8a6a2f 40%,#c9a24e 60%,#7a5c28);
 padding:14px;box-shadow:0 14px 28px rgba(40,25,5,.45),inset 0 0 0 2px #6b4e1e;flex:1;max-width:760px}
.passe{background:#f7f2e4;padding:10px}
.passe svg{display:block;width:100%;height:auto}
/* plaqueta de museu */
.plaqueta{background:#fbf8ef;border:1px solid #b8a888;box-shadow:0 3px 8px rgba(40,25,5,.25);
 padding:12px 14px;width:196px;font-size:13.5px;line-height:1.55}
.plaqueta h2{margin:0 0 2px;font-size:17px;font-weight:normal;font-style:italic}
.plaqueta .autor{color:#7a6440;margin-bottom:8px}
.plaqueta hr{border:none;border-top:1px solid #d8cba8}
.plaqueta .num{color:#8a6a2f;font-size:12px;letter-spacing:.12em}
/* obras menores nas laterais */
.lateral{display:flex;flex-direction:column;gap:18px}
.mini{background:linear-gradient(135deg,#a07c34,#7a5c28);padding:7px;box-shadow:0 8px 16px rgba(40,25,5,.4);cursor:pointer;border:none}
.mini .passe{padding:4px}.mini svg{display:block;width:118px;height:auto}
.mini span{display:block;text-align:center;font-size:11.5px;color:#f3e7d3;padding:4px 2px 1px;font-family:Georgia,serif;font-style:italic}
.mini:hover{filter:brightness(1.12)}
/* piso de tábuas e banco central */
.piso{height:86px;border-left:14px solid #4a3520;border-right:14px solid #4a3520;position:relative;
 background:repeating-linear-gradient(90deg,#9a6b38 0 92px,#855a2c 92px 96px),#9a6b38}
.piso:before{content:"";position:absolute;inset:0;background:linear-gradient(rgba(0,0,0,.18),rgba(255,235,200,.10))}
.banco{position:absolute;left:50%;top:16px;transform:translateX(-50%);width:330px}
.banco i{display:block;height:14px;background:linear-gradient(#c98f4e,#a8733a);border-radius:3px;box-shadow:0 4px 6px rgba(0,0,0,.4)}
.banco b{display:block;width:12px;height:34px;background:#4c3520;margin-top:2px}
.banco b:first-of-type{float:left;margin-left:26px}.banco b:last-of-type{float:right;margin-right:26px}
/* mesa do curador: controles */
.curador{background:#2e2114;border:2px solid #8a6a2f;border-radius:6px;margin-top:18px;padding:14px 18px;color:#f3e7d3}
.curador h2{margin:0 0 10px;font-size:18px;font-weight:normal;color:#e8cf8f}
.linha{display:flex;flex-wrap:wrap;gap:12px;align-items:center}
label{font-size:14px}select,input{background:#f7f2e4;border:1px solid #8a6a2f;border-radius:4px;padding:5px 7px;font-family:inherit}
button.acao{background:#c9a24e;border:none;border-radius:4px;padding:7px 16px;font-family:inherit;font-size:15px;cursor:pointer;color:#2e2114}
button.acao:hover{background:#dcb45e}
footer{color:#a98d68;font-size:13px;margin-top:14px;text-align:center}
@media(max-width:820px){.sala{flex-direction:column;align-items:center}.lateral{flex-direction:row}}
</style></head><body><div class="galeria">
<div class="parede">
<h1>ARA <b>828</b> · Arte Generativa</h1>
<p class="sub">galeria local — sistemas que criam arte ao vivo, sem sair da sua máquina (127.0.0.1:8280)</p>
<div class="sala">
 <div class="lateral" id="esquerda"></div>
 <div class="moldura"><div class="passe" id="obra">pendurando a obra…</div></div>
 <div>
  <div class="plaqueta">
   <div class="num" id="plaqueta-num">OBRA Nº 1</div>
   <h2 id="plaqueta-titulo">Correnteza</h2>
   <div class="autor">sistema generativo, 2026</div>
   <hr>
   <div id="plaqueta-corpo">campo de fluxo · semente 828</div>
  </div>
  <div class="lateral" id="direita" style="margin-top:18px"></div>
 </div>
</div>
</div>
<div class="piso"><div class="banco"><i></i><b></b><b></b></div></div>
<div class="curador">
<h2>Mesa do curador — gere uma obra nova</h2>
<div class="linha">
<label>Sistema <select id="sistema">
<option value="fluxo" selected>Campo de fluxo</option>
<option value="lsystem">L-system (planta fractal)</option>
<option value="automato">Autômato celular</option>
<option value="voronoi">Voronoi</option></select></label>
<label>Semente <input id="semente" type="number" value="828" style="width:90px"></label>
<label>Paleta <select id="paleta">
<option value="oceano" selected>Oceano</option>
<option value="por-do-sol">Pôr do sol</option>
<option value="floresta">Floresta</option>
<option value="tinta">Tinta e papel</option></select></label>
<button class="acao" id="gerar">Gerar e pendurar</button>
<button class="acao" id="sortear">Semente ao acaso</button>
</div>
</div>
<footer>Mesma semente, mesma obra — byte a byte. Pela CLI: <code>ara828 gerar --sistema fluxo --semente 828 --saida obra.svg</code></footer>
</div>
<script>
const EXPOSICAO=[
 {titulo:'Correnteza',sistema:'fluxo',semente:828,paleta:'oceano'},
 {titulo:'Samambaia de inverno',sistema:'lsystem',semente:42,paleta:'floresta'},
 {titulo:'Regra trinta',sistema:'automato',semente:30,paleta:'tinta'},
 {titulo:'Territórios do entardecer',sistema:'voronoi',semente:7,paleta:'por-do-sol'}];
async function buscar(sistema,semente,paleta){
 const r=await fetch('/api/obra?sistema='+sistema+'&semente='+semente+'&paleta='+paleta);
 return r.json();}
function pendurar(obra,titulo,num){
 document.getElementById('obra').innerHTML=obra.svg;
 document.getElementById('plaqueta-titulo').textContent=titulo;
 document.getElementById('plaqueta-num').textContent='OBRA Nº '+num;
 document.getElementById('plaqueta-corpo').innerHTML=
  obra.nome.toLowerCase()+'<br>semente '+obra.semente+' · paleta '+obra.paleta+
  '<br>'+obra.elementos+' elementos<br><em>'+obra.detalhe+'</em>';}
async function montarLaterais(){
 const esq=document.getElementById('esquerda'),dir=document.getElementById('direita');
 for(let i=0;i<EXPOSICAO.length;i++){const e=EXPOSICAO[i];
  const obra=await buscar(e.sistema,e.semente,e.paleta);
  const b=document.createElement('button');b.className='mini';
  b.innerHTML='<div class="passe">'+obra.svg+'</div><span>'+e.titulo+'</span>';
  b.onclick=()=>{pendurar(obra,e.titulo,i+1);
   document.getElementById('sistema').value=e.sistema;
   document.getElementById('semente').value=e.semente;
   document.getElementById('paleta').value=e.paleta;};
  (i%2===0?esq:dir).appendChild(b);
  if(i===0)pendurar(obra,e.titulo,1);}}
document.getElementById('gerar').onclick=async()=>{
 const sistema=document.getElementById('sistema').value,
 semente=document.getElementById('semente').value,
 paleta=document.getElementById('paleta').value;
 const obra=await buscar(sistema,semente,paleta);
 pendurar(obra,'Sem título (semente '+semente+')','—');};
document.getElementById('sortear').onclick=()=>{
 document.getElementById('semente').value=Math.floor(Math.random()*100000);
 document.getElementById('gerar').click();};
montarLaterais();
</script></body></html>
`
