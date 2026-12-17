package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1064 — Urban Mobility Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#123a63,transparent),radial-gradient(820px 520px at 112% 112%,#0b2a4a,transparent),#060d18;color:#eaf3ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cfe2f7;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#5aa9ff,#7cc4ff);color:#06121f}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9db9d9;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,460px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.ctl{margin:20px 0}.ctl label{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;font-weight:700;margin-bottom:10px}
.ctl .val{color:#5aa9ff;font-size:22px;font-weight:800}
input[type=range]{width:100%;appearance:none;-webkit-appearance:none;height:12px;border-radius:999px;background:linear-gradient(90deg,#5aa9ff var(--p,50%),rgba(255,255,255,.14) var(--p,50%));outline:none}
input[type=range]::-webkit-slider-thumb{-webkit-appearance:none;width:30px;height:30px;border-radius:50%;background:#eaf3ff;border:4px solid #5aa9ff;box-shadow:0 0 18px #5aa9ff;cursor:pointer}
input[type=range]::-moz-range-thumb{width:24px;height:24px;border-radius:50%;background:#eaf3ff;border:4px solid #5aa9ff;box-shadow:0 0 18px #5aa9ff;cursor:pointer}
.row{display:flex;flex-wrap:wrap;gap:14px}.row .fld{flex:1 1 150px}
.fld label{display:block;font-weight:700;margin-bottom:8px}
.fld input{width:100%;border-radius:14px;border:1px solid rgba(255,255,255,.2);background:#081426;color:#eaf3ff;padding:12px;font-size:16px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#5aa9ff,#7cc4ff);color:#06121f;cursor:pointer;margin-top:18px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:clamp(26px,4vw,38px);display:block;line-height:1.1}.kpi span{color:#9db9d9;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.kpi .u{color:#5aa9ff;font-size:15px;font-weight:700}
.modalbar{display:flex;height:44px;border-radius:14px;overflow:hidden;margin:12px 0 8px;border:1px solid rgba(255,255,255,.2)}
.modalbar div{display:flex;align-items:center;justify-content:center;font-weight:800;color:#06121f;min-width:0;white-space:nowrap;overflow:hidden;transition:width .45s}
.seg-bus{background:#5aa9ff}.seg-bike{background:#34d399}.seg-car{background:#f59e0b}
.legend{display:flex;flex-wrap:wrap;gap:16px;color:#cfe2f7;font-size:14px}
.dot{display:inline-block;width:12px;height:12px;border-radius:4px;margin-right:6px}
.deltas{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}
.delta{border-radius:999px;padding:8px 14px;font-weight:700;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14)}
.delta.good{color:#6ee7b7;border-color:#34d39966}.delta.bad{color:#fca5a5;border-color:#ef444466}
.note{color:#8aa8c4;font-size:14px;line-height:1.55;margin-top:18px}
h2{margin:4px 0 8px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1064</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="lab"></h2><p class="note" style="margin-top:0" data-i18n="hint"></p>
<div class="ctl"><label><span data-i18n="buslane"></span><span class="val" id="v-bus">45 km</span></label>
<input type="range" id="s-bus" min="0" max="100" step="1" value="45"></div>
<div class="ctl"><label><span data-i18n="bikelane"></span><span class="val" id="v-bike">60 km</span></label>
<input type="range" id="s-bike" min="0" max="100" step="1" value="60"></div>
<div class="ctl"><label><span data-i18n="charge"></span><span class="val" id="v-charge">8</span></label>
<input type="range" id="s-charge" min="0" max="30" step="0.5" value="8"></div>
<div class="row">
<div class="fld"><label data-i18n="trips"></label><input type="number" id="n-trips" min="1" max="10000000" step="1000" value="120000"></div>
<div class="fld"><label data-i18n="avgtrip"></label><input type="number" id="n-avg" min="0.5" max="100" step="0.5" value="7.5"></div>
</div>
<button class="btn" id="reset" data-i18n="reset"></button>
<p id="msg" class="note"></p></section>
<section class="card"><h2 data-i18n="projection"></h2>
<div class="kpis">
<div class="kpi"><span data-i18n="avgtime"></span><b id="k-time">–</b><span class="u" data-i18n="minutes"></span></div>
<div class="kpi"><span data-i18n="bustime"></span><b id="k-bustime">–</b><span class="u" data-i18n="minutes"></span></div>
<div class="kpi"><span data-i18n="emissions"></span><b id="k-em">–</b><span class="u">kg CO2<span data-i18n="perday"></span></span></div>
<div class="kpi"><span data-i18n="fluidity"></span><b id="k-flu">–</b><span class="u">/100</span></div>
<div class="kpi"><span data-i18n="revenue"></span><b id="k-rev">–</b><span class="u" data-i18n="perday"></span></div>
</div>
<h2 style="margin-top:22px" data-i18n="modal"></h2>
<div class="modalbar"><div class="seg-bus" id="seg-bus"></div><div class="seg-bike" id="seg-bike"></div><div class="seg-car" id="seg-car"></div></div>
<div class="legend">
<span><i class="dot" style="background:#5aa9ff"></i><span data-i18n="bus"></span> <strong id="l-bus">–</strong></span>
<span><i class="dot" style="background:#34d399"></i><span data-i18n="bike"></span> <strong id="l-bike">–</strong></span>
<span><i class="dot" style="background:#f59e0b"></i><span data-i18n="car"></span> <strong id="l-car">–</strong></span>
</div>
<h2 style="margin-top:22px" data-i18n="vsbase"></h2>
<div class="deltas" id="deltas"></div>
</section>
</div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Urban Mobility Lab",subtitle:"Simulate urban mobility scenarios and experiments: drag the bus-lane, bike-lane and congestion-charge sliders and watch travel time, emissions and modal share react — local and private.",lab:"Experiment bench",hint:"Every slider re-runs the deterministic model on this machine, against a baseline city with no lanes and no charge.",buslane:"Bus lanes",bikelane:"Bike lanes",charge:"Congestion charge per car trip",trips:"Trips per day",avgtrip:"Average trip (km)",projection:"Live projection",avgtime:"Average trip",bustime:"Bus trip",emissions:"Emissions",fluidity:"Fluidity index",revenue:"Charge revenue",modal:"Estimated modal share",bus:"Bus",bike:"Bike",car:"Car",vsbase:"Versus baseline",reset:"Reset to demo scenario",minutes:"minutes",perday:"/day",err:"Scenario out of range — check the numbers.",limits:"Honest limits: an illustrative toy model with fixed elasticities, meant for exploring trade-offs. It is not an official transport study and does not replace the city transport authority, traffic counts or professional planning."},
pt:{title:"Laboratório de Mobilidade Urbana",subtitle:"Simule cenários e experimentos de mobilidade urbana: arraste os sliders de faixa de ônibus, ciclovia e pedágio urbano e veja tempo de viagem, emissões e participação modal reagirem — local e privado.",lab:"Bancada de experimentos",hint:"Cada slider roda de novo o modelo determinístico nesta máquina, contra uma cidade base sem faixas e sem pedágio.",buslane:"Faixas de ônibus",bikelane:"Ciclovias",charge:"Pedágio urbano por viagem de carro",trips:"Viagens por dia",avgtrip:"Viagem média (km)",projection:"Projeção ao vivo",avgtime:"Viagem média",bustime:"Viagem de ônibus",emissions:"Emissões",fluidity:"Índice de fluidez",revenue:"Arrecadação do pedágio",modal:"Participação modal estimada",bus:"Ônibus",bike:"Bike",car:"Carro",vsbase:"Contra o cenário base",reset:"Voltar ao cenário demo",minutes:"minutos",perday:"/dia",err:"Cenário fora da faixa — confira os números.",limits:"Limites honestos: um modelo ilustrativo de brinquedo, com elasticidades fixas, para explorar trocas e compromissos. Não é um estudo oficial de transporte e não substitui o órgão de trânsito, contagens de tráfego nem planejamento profissional."},
es:{title:"Laboratorio de Movilidad Urbana",subtitle:"Simula escenarios y experimentos de movilidad urbana: arrastra los controles de carril bus, ciclovía y peaje urbano y mira cómo reaccionan el tiempo de viaje, las emisiones y el reparto modal — local y privado.",lab:"Banco de experimentos",hint:"Cada control vuelve a ejecutar el modelo determinista en esta máquina, contra una ciudad base sin carriles y sin peaje.",buslane:"Carriles bus",bikelane:"Ciclovías",charge:"Peaje urbano por viaje en coche",trips:"Viajes por día",avgtrip:"Viaje medio (km)",projection:"Proyección en vivo",avgtime:"Viaje medio",bustime:"Viaje en bus",emissions:"Emisiones",fluidity:"Índice de fluidez",revenue:"Recaudación del peaje",modal:"Reparto modal estimado",bus:"Bus",bike:"Bici",car:"Coche",vsbase:"Contra el escenario base",reset:"Volver al escenario demo",minutes:"minutos",perday:"/día",err:"Escenario fuera de rango — revisa los números.",limits:"Límites honestos: un modelo ilustrativo de juguete, con elasticidades fijas, para explorar compensaciones. No es un estudio oficial de transporte y no sustituye a la autoridad de transporte, los conteos de tráfico ni la planificación profesional."}};
let lang=localStorage.getItem("ara1064-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, timer=null;
const $=id=>document.getElementById(id);
function locale(){return lang==="pt"?"pt-BR":lang==="es"?"es-ES":"en-US";}
function fmt(v,d){return v.toLocaleString(locale(),{minimumFractionDigits:d,maximumFractionDigits:d});}
function paintRange(el){const p=(el.value-el.min)/(el.max-el.min)*100;el.style.setProperty("--p",p+"%");}
function sliderLabels(){$("v-bus").textContent=$("s-bus").value+" km";
 $("v-bike").textContent=$("s-bike").value+" km";
 $("v-charge").textContent=fmt(parseFloat($("s-charge").value),1);
 ["s-bus","s-bike","s-charge"].forEach(id=>paintRange($(id)));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 sliderLabels(); if(data)render();}
function signed(v,d){return (v>0?"+":"")+fmt(v,d);}
function render(){const d=data,t=I18N[lang];
 $("k-time").textContent=fmt(d.avg_trip_min,1);
 $("k-bustime").textContent=fmt(d.bus_trip_min,1);
 $("k-em").textContent=fmt(d.emissions_kg_co2_day,0);
 $("k-flu").textContent=fmt(d.fluidity_index,1);
 $("k-rev").textContent=fmt(d.revenue_per_day,0);
 const segs=[["seg-bus",d.bus_share_pct],["seg-bike",d.bike_share_pct],["seg-car",d.car_share_pct]];
 segs.forEach(s=>{const el=$(s[0]);el.style.width=s[1]+"%";el.textContent=s[1]>=12?fmt(s[1],1)+"%":"";});
 $("l-bus").textContent=fmt(d.bus_share_pct,1)+"%";
 $("l-bike").textContent=fmt(d.bike_share_pct,1)+"%";
 $("l-car").textContent=fmt(d.car_share_pct,1)+"%";
 const pills=[
  [t.avgtime,signed(d.delta_time_min,1)+" min ("+signed(d.delta_time_pct,1)+"%)",d.delta_time_min<=0],
  [t.emissions,signed(d.delta_emissions_pct,1)+"%",d.delta_emissions_kg<=0],
  [t.car,signed(d.delta_car_share_pp,1)+" pp",d.delta_car_share_pp<=0],
  [t.fluidity,signed(d.delta_fluidity,1),d.delta_fluidity>=0]];
 $("deltas").innerHTML=pills.map(p=>'<span class="delta '+(p[2]?"good":"bad")+'">'+p[0]+" "+p[1]+"</span>").join("");}
async function simulate(){const body={bus_lane_km:parseFloat($("s-bus").value),
  bike_lane_km:parseFloat($("s-bike").value),
  congestion_charge:parseFloat($("s-charge").value),
  base_trips_per_day:parseFloat($("n-trips").value),
  avg_trip_km:parseFloat($("n-avg").value)};
 try{const r=await fetch("/api/simulate",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
  if(!r.ok)throw 0; data=await r.json(); $("msg").textContent=""; render();}
 catch(e){$("msg").textContent=I18N[lang].err;}}
function queue(){sliderLabels();clearTimeout(timer);timer=setTimeout(simulate,120);}
["s-bus","s-bike","s-charge","n-trips","n-avg"].forEach(id=>$(id).addEventListener("input",queue));
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1064-lang",lang);apply();});
$("reset").onclick=()=>{$("s-bus").value=45;$("s-bike").value=60;$("s-charge").value=8;$("n-trips").value=120000;$("n-avg").value=7.5;queue();};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>`
