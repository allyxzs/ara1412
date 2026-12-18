package main

import "strings"

// Trilingual dictionaries (EN default / PT / ES), embedded as JSON so the
// page and the tests read exactly the same strings.
const i18nJSON = `{"en":{"title":"Mission Timeline","subtitle":"A ribbon of landmark space missions across agencies and eras — filter it, tap a node, travel from Sputnik to Europa Clipper. Local and private.","missions":"Missions","agencies":"Agencies","crewed":"Crewed","span":"Years of history","search":"Search mission…","all":"All","reset":"Reset filters","ribbon":"The mission ribbon","detail":"Mission detail","launch":"Launch","agency":"Agency","type":"Type","destination":"Destination","crew":"Crew","status":"Status","era":"Era","results":"missions shown","none":"No mission matches these filters.","limits":"Honest limits: a curated local catalog of 28 landmark missions with rounded public facts — not a complete launch registry and not an official agency source. For authoritative data, check NASA, ESA, JAXA, ISRO, CNSA or Roscosmos.","type_crewed":"Crewed","type_robotic":"Robotic","type_station":"Station","type_telescope":"Telescope","dest_earth-orbit":"Earth orbit","dest_moon":"Moon","dest_mars":"Mars","dest_outer":"Outer planets","dest_deep":"Deep space","dest_sun":"Sun","dest_asteroid":"Asteroid / comet","era_dawn":"Dawn (1957–1969)","era_expansion":"Expansion (1970–1989)","era_stations":"Stations & telescopes (1990–2009)","era_renaissance":"Renaissance (2010– )","status_active":"Active","status_completed":"Completed","people":"people","uncrewed":"uncrewed"},"pt":{"title":"Linha do Tempo de Missões","subtitle":"Uma fita de missões espaciais marcantes entre agências e eras — filtre, toque num nó e viaje do Sputnik à Europa Clipper. Local e privado.","missions":"Missões","agencies":"Agências","crewed":"Tripuladas","span":"Anos de história","search":"Buscar missão…","all":"Todas","reset":"Limpar filtros","ribbon":"A fita de missões","detail":"Detalhe da missão","launch":"Lançamento","agency":"Agência","type":"Tipo","destination":"Destino","crew":"Tripulação","status":"Status","era":"Era","results":"missões exibidas","none":"Nenhuma missão corresponde a esses filtros.","limits":"Limites honestos: catálogo local curado de 28 missões marcantes com fatos públicos arredondados — não é um registro completo de lançamentos nem fonte oficial de agência. Para dados autoritativos, consulte NASA, ESA, JAXA, ISRO, CNSA ou Roscosmos.","type_crewed":"Tripulada","type_robotic":"Robótica","type_station":"Estação","type_telescope":"Telescópio","dest_earth-orbit":"Órbita da Terra","dest_moon":"Lua","dest_mars":"Marte","dest_outer":"Planetas externos","dest_deep":"Espaço profundo","dest_sun":"Sol","dest_asteroid":"Asteroide / cometa","era_dawn":"Aurora (1957–1969)","era_expansion":"Expansão (1970–1989)","era_stations":"Estações e telescópios (1990–2009)","era_renaissance":"Renascimento (2010– )","status_active":"Ativa","status_completed":"Concluída","people":"pessoas","uncrewed":"sem tripulação"},"es":{"title":"Línea de Tiempo de Misiones","subtitle":"Una cinta de misiones espaciales emblemáticas entre agencias y eras: filtra, toca un nodo y viaja del Sputnik a Europa Clipper. Local y privado.","missions":"Misiones","agencies":"Agencias","crewed":"Tripuladas","span":"Años de historia","search":"Buscar misión…","all":"Todas","reset":"Borrar filtros","ribbon":"La cinta de misiones","detail":"Detalle de la misión","launch":"Lanzamiento","agency":"Agencia","type":"Tipo","destination":"Destino","crew":"Tripulación","status":"Estado","era":"Era","results":"misiones mostradas","none":"Ninguna misión coincide con estos filtros.","limits":"Límites honestos: catálogo local curado de 28 misiones emblemáticas con datos públicos redondeados; no es un registro completo de lanzamientos ni una fuente oficial de agencia. Para datos autorizados, consulta NASA, ESA, JAXA, ISRO, CNSA o Roscosmos.","type_crewed":"Tripulada","type_robotic":"Robótica","type_station":"Estación","type_telescope":"Telescopio","dest_earth-orbit":"Órbita terrestre","dest_moon":"Luna","dest_mars":"Marte","dest_outer":"Planetas exteriores","dest_deep":"Espacio profundo","dest_sun":"Sol","dest_asteroid":"Asteroide / cometa","era_dawn":"Amanecer (1957–1969)","era_expansion":"Expansión (1970–1989)","era_stations":"Estaciones y telescopios (1990–2009)","era_renaissance":"Renacimiento (2010– )","status_active":"Activa","status_completed":"Completada","people":"personas","uncrewed":"sin tripulación"}}`

func pageHTML() string {
	return strings.Replace(pageTemplate, "__I18N__", i18nJSON, 1)
}

const pageTemplate = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1412 — Mission Timeline</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(1000px 520px at 12% -10%,#1d3a6e,transparent),radial-gradient(820px 520px at 112% 112%,#123a7a,transparent),#060b1c;color:#eaf2ff}
.wrap{max-width:1220px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 15px;background:transparent;color:#c9def8;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#60a5fa,#2563eb);color:#fff}
h1{font-size:clamp(32px,5.4vw,56px);margin:20px 0 4px;letter-spacing:-.02em}
.sub{color:#a9c4e8;max-width:780px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin:22px 0}
.kpi{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.13);border-radius:22px;padding:16px;backdrop-filter:blur(14px)}
.kpi b{font-size:42px;display:block;color:#60a5fa;line-height:1.05}
.kpi span{color:#a9c4e8;font-size:12px;text-transform:uppercase;letter-spacing:.09em}
.card{background:rgba(255,255,255,.065);border:1px solid rgba(255,255,255,.14);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38);margin-top:18px}
.filters{display:flex;flex-wrap:wrap;gap:12px;align-items:center}
.filters input,.filters select{background:#0a1730;color:#eaf2ff;border:1px solid rgba(255,255,255,.22);border-radius:999px;padding:11px 18px;font-size:15px;min-width:0}
.chip{border:1px solid rgba(96,165,250,.55);background:rgba(96,165,250,.12);color:#dbeafe;border-radius:999px;padding:9px 16px;font-weight:700;cursor:pointer}
.chip.on{background:linear-gradient(90deg,#60a5fa,#2563eb);color:#fff;border-color:transparent}
.ribbon-scroll{overflow-x:auto;padding:8px 2px 14px}
.ribbon{position:relative;width:1760px;height:330px}
.band{position:absolute;top:0;bottom:34px;border-radius:20px;background:rgba(255,255,255,.045)}
.band span{position:absolute;left:12px;bottom:8px;color:#7ea6d8;font-weight:800;font-size:14px}
.ribbon-line{position:absolute;left:0;right:0;top:150px;height:7px;border-radius:99px;background:linear-gradient(90deg,#1e40af,#60a5fa,#93c5fd,#2563eb);box-shadow:0 0 24px rgba(96,165,250,.65)}
.node{position:absolute;top:150px;transform:translate(-50%,-50%);width:26px;height:26px;border-radius:50%;border:4px solid #dbeafe;background:#0a1730;cursor:pointer;padding:0;z-index:3}
.node.crewed{background:#60a5fa}.node.sel{background:#fff;box-shadow:0 0 0 8px rgba(96,165,250,.35),0 0 28px #60a5fa}
.stem{position:absolute;top:150px;width:2px;background:rgba(147,197,253,.65);transform:translateX(-50%)}
.tag{position:absolute;transform:translateX(-50%);width:132px;text-align:center;background:rgba(10,23,48,.88);border:1px solid rgba(147,197,253,.4);border-radius:16px;padding:8px 6px;cursor:pointer;color:#eaf2ff}
.tag b{display:block;font-size:13px;line-height:1.25}.tag span{color:#60a5fa;font-weight:800;font-size:13px}
.tag.sel{border-color:#fff;background:rgba(37,99,235,.75)}
.detail{display:grid;grid-template-columns:minmax(240px,1fr) 2fr;gap:20px}
@media(max-width:760px){.detail{grid-template-columns:1fr}}
.detail h2{font-size:34px;margin:0 0 6px}.detail .year{font-size:56px;font-weight:800;color:#60a5fa;line-height:1}
.meta{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:12px;margin-top:14px}
.meta div{background:rgba(255,255,255,.06);border-radius:16px;padding:12px}
.meta span{display:block;color:#a9c4e8;font-size:11px;text-transform:uppercase;letter-spacing:.08em}
.meta b{font-size:17px}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:14px;margin-top:16px}
.mcard{text-align:left;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;color:#eaf2ff;cursor:pointer}
.mcard b{font-size:18px}.mcard .y{color:#60a5fa;font-weight:800;font-size:22px}
.mcard p{color:#b9d0ee;line-height:1.45;margin:8px 0 0;font-size:14px}
.note{color:#93aed4;font-size:14px;line-height:1.55;margin-top:18px}
.count{color:#93c5fd;font-weight:800}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 12px">ARA 1412 · Mission Timeline</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="missions"></span><b id="k-total">–</b></div>
<div class="kpi"><span data-i18n="agencies"></span><b id="k-agencies">–</b></div>
<div class="kpi"><span data-i18n="crewed"></span><b id="k-crewed">–</b></div>
<div class="kpi"><span data-i18n="span"></span><b id="k-span">–</b></div></div>
<section class="card"><div class="filters">
<input id="q" type="search" style="flex:1 1 200px">
<select id="agency"></select>
<span id="types" style="display:contents"></span>
<span id="eras" style="display:contents"></span>
<button class="chip" id="reset" data-i18n="reset"></button>
<span class="count"><span id="count">–</span> <span data-i18n="results"></span></span>
</div></section>
<section class="card"><h2 data-i18n="ribbon" style="margin-top:0"></h2>
<div class="ribbon-scroll"><div class="ribbon" id="ribbon"></div></div>
<p class="note" id="none" hidden data-i18n="none"></p></section>
<section class="card"><div class="detail" id="detail"></div></section>
<div class="grid" id="grid"></div>
<p class="note" data-i18n="limits"></p>
</div>
<script id="i18n-data" type="application/json">__I18N__</script>
<script>
const I18N=JSON.parse(document.getElementById("i18n-data").textContent);
let lang=localStorage.getItem("ara1412-lang")||"en"; if(!I18N[lang])lang="en";
let full=null,data=null,sel=null;
const F={agency:"",type:"",era:"",query:""};
const TYPES=["crewed","robotic","station","telescope"],ERAS=["dawn","expansion","stations","renaissance"];
function eraOf(y){return y<=1969?"dawn":y<=1989?"expansion":y<=2009?"stations":"renaissance";}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function chips(el,values,prefix,key){const t=I18N[lang];
 el.innerHTML='<button class="chip'+(F[key]===""?" on":"")+'" data-v="">'+t.all+"</button>"+
  values.map(v=>'<button class="chip'+(F[key]===v?" on":"")+'" data-v="'+v+'">'+t[prefix+v]+"</button>").join("");
 el.querySelectorAll("button").forEach(b=>b.onclick=()=>{F[key]=b.dataset.v;refresh();});}
function render(){const t=I18N[lang];if(!data)return;
 document.getElementById("count").textContent=data.missions.length;
 document.getElementById("none").hidden=data.missions.length>0;
 const ag=document.getElementById("agency");
 const agencies=[...new Set(full.missions.map(m=>m.agency))].sort();
 ag.innerHTML='<option value="">'+t.agency+": "+t.all+"</option>"+agencies.map(a=>'<option'+(F.agency===a?" selected":"")+">"+a+"</option>").join("");
 chips(document.getElementById("types"),TYPES,"type_","type");
 chips(document.getElementById("eras"),ERAS,"era_","era");
 const R=document.getElementById("ribbon");let h="";
 for(let d=1950;d<=2020;d+=10){const x=(d-1955)/71*1760,w=10/71*1760;
  if((d/10)%2===0)h+='<div class="band" style="left:'+x+'px;width:'+w+'px"><span>'+d+"s</span></div>";}
 h+='<div class="ribbon-line"></div>';
 data.missions.forEach((m,i)=>{const y=+m.launch.slice(0,4),x=(y-1955)/71*1760,up=i%2===0;
  const top=up?18:212,stemTop=up?92:157,stemH=up?58:55;
  h+='<div class="stem" style="left:'+x+"px;top:"+stemTop+"px;height:"+stemH+'px"></div>';
  h+='<button class="tag'+(sel===m.name?" sel":"")+'" data-name="'+esc(m.name)+'" style="left:'+x+"px;top:"+top+'px"><span>'+y+"</span><b>"+esc(m.name)+"</b></button>";
  h+='<button class="node '+(m.type==="crewed"?"crewed":"")+(sel===m.name?" sel":"")+'" data-name="'+esc(m.name)+'" aria-label="'+esc(m.name)+'" style="left:'+x+'px"></button>';});
 R.innerHTML=h;
 R.querySelectorAll("[data-name]").forEach(b=>b.onclick=()=>{sel=b.dataset.name;render();});
 const m=data.missions.find(x=>x.name===sel)||data.missions[0];
 const D=document.getElementById("detail");
 if(m){sel=m.name;const y=+m.launch.slice(0,4);
  D.innerHTML='<div><div class="year">'+y+"</div><h2>"+esc(m.name)+"</h2><p class=\"sub\">"+esc(m.summary[lang])+"</p></div>"+
  '<div><h3 style="margin-top:0">'+t.detail+'</h3><div class="meta">'+
  [[t.launch,m.launch],[t.agency,m.agency],[t.type,t["type_"+m.type]],[t.destination,t["dest_"+m.destination]],
   [t.crew,m.crew>0?m.crew+" "+t.people:t.uncrewed],[t.status,t["status_"+m.status]],[t.era,t["era_"+eraOf(y)]]]
   .map(p=>"<div><span>"+p[0]+"</span><b>"+esc(p[1])+"</b></div>").join("")+"</div></div>";
 } else D.innerHTML="<p>"+t.none+"</p>";
 document.getElementById("grid").innerHTML=data.missions.map(m=>
  '<button class="mcard" data-name="'+esc(m.name)+'"><span class="y">'+m.launch.slice(0,4)+"</span><br><b>"+esc(m.name)+
  "</b> · "+esc(m.agency)+"<p>"+esc(m.summary[lang])+"</p></button>").join("");
 document.querySelectorAll("#grid [data-name]").forEach(b=>b.onclick=()=>{sel=b.dataset.name;render();
  document.getElementById("detail").scrollIntoView({behavior:"smooth",block:"center"});});}
async function refresh(){const r=await fetch("/api/explore",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(F)});
 data=await r.json();render();}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 document.getElementById("q").placeholder=I18N[lang].search;render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1412-lang",lang);apply();});
document.getElementById("q").addEventListener("input",e=>{F.query=e.target.value;refresh();});
document.getElementById("agency").addEventListener("change",e=>{F.agency=e.target.value;refresh();});
document.getElementById("reset").onclick=()=>{F.agency=F.type=F.era=F.query="";document.getElementById("q").value="";refresh();};
fetch("/api/demo").then(r=>r.json()).then(d=>{full=d;data=d;sel="Apollo 11";
 document.getElementById("k-total").textContent=d.stats.total;
 document.getElementById("k-agencies").textContent=d.stats.agencies;
 document.getElementById("k-crewed").textContent=d.stats.crewed;
 document.getElementById("k-span").textContent=d.stats.span_years;apply();});
apply();
</script></body></html>
`
