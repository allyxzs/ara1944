package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Brazilian Regional Cuisine Atlas · ara1944</title>
<style>
:root{--acc:#a78bfa}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#a78bfa33,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(25px,4.2vw,40px);margin:0;letter-spacing:-.02em}h1 .num{color:#a78bfa}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px);max-width:760px}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#a78bfa;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:560px}.hero p{color:#a78bfa;font-weight:700;margin:8px 0 0}
.form{display:grid;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#a78bfa;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#a78bfa;border:1.5px solid #a78bfa;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#a78bfa14;border:1px solid #a78bfa55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px;text-align:left}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px;min-width:0}
.stat b{display:block;font-size:clamp(19px,2.6vw,27px);color:#a78bfa;word-break:break-word;line-height:1.25}
.stat b.long{font-size:16px;color:#e8edf5;font-weight:650}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:minmax(0,.9fr) minmax(0,1.1fr);gap:18px}@media(max-width:820px){.wrap{grid-template-columns:1fr}}.hero{order:2}.form{grid-template-columns:1fr 1fr!important}.grid{grid-template-columns:repeat(auto-fit,minmax(190px,1fr))}
</style></head><body>
<header><div><h1><span class="num">ara1944</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="100%" height="200" role="img" aria-label="hero"><path d="M96 30 L168 18 L236 40 L272 78 L246 118 L224 158 L186 190 L150 168 L104 150 L70 108 L78 62 Z" fill="#171233" stroke="#a78bfa" stroke-width="4" stroke-linejoin="round"/><circle cx="118" cy="58" r="13" fill="#4ade80"/><circle cx="118" cy="58" r="21" fill="none" stroke="#4ade80" stroke-width="2" opacity="0.5"/><circle cx="238" cy="82" r="13" fill="#f59e0b"/><circle cx="238" cy="82" r="21" fill="none" stroke="#f59e0b" stroke-width="2" opacity="0.5"/><circle cx="168" cy="108" r="13" fill="#a78bfa"/><circle cx="168" cy="108" r="21" fill="none" stroke="#a78bfa" stroke-width="2" opacity="0.5"/><circle cx="212" cy="138" r="13" fill="#38bdf8"/><circle cx="212" cy="138" r="21" fill="none" stroke="#38bdf8" stroke-width="2" opacity="0.5"/><circle cx="178" cy="168" r="13" fill="#f472b6"/><circle cx="178" cy="168" r="21" fill="none" stroke="#f472b6" stroke-width="2" opacity="0.5"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Brazilian Regional Cuisine Atlas", "subtitle": "Five regions, fifteen signature dishes, one tasty map of Brazil.", "hero": "Tap a region of the flavour map", "run": "Open the atlas", "demo": "Load demo", "result": "Regional menu", "note": "Regional cooking varies by home and town — treat this as a starting map.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "r_warnings": "Warnings", "f_region": "Region", "f_servings": "Servings", "f_heat_tolerance": "Heat tolerance (0–3)", "f_minutes_available": "Minutes available", "opt_north": "North", "opt_northeast": "Northeast", "opt_central_west": "Central-West", "opt_southeast": "Southeast", "opt_south": "South", "r_region": "Region", "r_dishes": "Signature dishes", "r_dishes_count": "Dishes", "r_signature_ingredients": "Signature ingredients", "r_shopping": "Shopping sketch", "r_total_minutes": "Total minutes", "r_est_cost_total": "Estimated ingredient cost", "r_cost_per_serving": "Cost per serving", "r_heat_peak": "Heat peak (0–3)", "w_heat_adjust": "A hotter signature dish was left out for your tolerance.", "w_long_cook": "Long cooking ahead: start early and cook in stages.", "w_regional_sourcing": "Some ingredients are regional: source them carefully or substitute respectfully.", "w_time_tight": "Time is tight for the full menu: fewer dishes were chosen."}, "pt": {"title": "Brazilian Regional Cuisine Atlas", "subtitle": "Cinco regiões, quinze pratos-assinatura, um mapa saboroso do Brasil.", "hero": "Toque numa região do mapa de sabores", "run": "Abrir o atlas", "demo": "Carregar demo", "result": "Cardápio regional", "note": "A cozinha regional varia por casa e cidade — trate isto como um mapa inicial.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "r_warnings": "Alertas", "f_region": "Região", "f_servings": "Porções", "f_heat_tolerance": "Tolerância a pimenta (0–3)", "f_minutes_available": "Minutos disponíveis", "opt_north": "Norte", "opt_northeast": "Nordeste", "opt_central_west": "Centro-Oeste", "opt_southeast": "Sudeste", "opt_south": "Sul", "r_region": "Região", "r_dishes": "Pratos-assinatura", "r_dishes_count": "Pratos", "r_signature_ingredients": "Ingredientes-assinatura", "r_shopping": "Esboço de compras", "r_total_minutes": "Minutos totais", "r_est_cost_total": "Custo estimado de ingredientes", "r_cost_per_serving": "Custo por porção", "r_heat_peak": "Pico de pimenta (0–3)", "w_heat_adjust": "Um prato-assinatura mais apimentado ficou de fora pela sua tolerância.", "w_long_cook": "Cozimento longo à frente: comece cedo e cozinhe em etapas.", "w_regional_sourcing": "Alguns ingredientes são regionais: procure com cuidado ou substitua com respeito.", "w_time_tight": "O tempo é curto para o cardápio completo: menos pratos foram escolhidos."}, "es": {"title": "Brazilian Regional Cuisine Atlas", "subtitle": "Cinco regiones, quince platos insignia, un mapa sabroso de Brasil.", "hero": "Toca una región del mapa de sabores", "run": "Abrir el atlas", "demo": "Cargar demo", "result": "Menú regional", "note": "La cocina regional varía por casa y pueblo: tómalo como un mapa inicial.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "r_warnings": "Avisos", "f_region": "Región", "f_servings": "Porciones", "f_heat_tolerance": "Tolerancia al picante (0–3)", "f_minutes_available": "Minutos disponibles", "opt_north": "Norte", "opt_northeast": "Noreste", "opt_central_west": "Centro-Oeste", "opt_southeast": "Sureste", "opt_south": "Sur", "r_region": "Región", "r_dishes": "Platos insignia", "r_dishes_count": "Platos", "r_signature_ingredients": "Ingredientes insignia", "r_shopping": "Esbozo de compras", "r_total_minutes": "Minutos totales", "r_est_cost_total": "Costo estimado de ingredientes", "r_cost_per_serving": "Costo por porción", "r_heat_peak": "Pico de picante (0–3)", "w_heat_adjust": "Un plato insignia más picante quedó fuera por tu tolerancia.", "w_long_cook": "Cocción larga por delante: empieza temprano y cocina por etapas.", "w_regional_sourcing": "Algunos ingredientes son regionales: búscalos con cuidado o sustituye con respeto.", "w_time_tight": "El tiempo es justo para el menú completo: se eligieron menos platos."}};
var FIELDS=[{"id": "region", "type": "select", "options": ["north", "northeast", "central_west", "southeast", "south"], "default": "northeast"}, {"id": "servings", "type": "number", "options": null, "default": 4}, {"id": "heat_tolerance", "type": "number", "options": null, "default": 2}, {"id": "minutes_available", "type": "number", "options": null, "default": 240}];
var lang=localStorage.getItem("ara1944-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  if(typeof v==="string"&&t("opt_"+v)!==("opt_"+v))return t("opt_"+v);
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");var s=fmt(data[k]);b.textContent=s;
      if(s.length>26)b.className="long";
      var sp=document.createElement("span");sp.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(sp);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1944-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
