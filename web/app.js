const $ = id => document.getElementById(id);
let TOKEN = localStorage.getItem('teatrace_token') || '';
let USER = null, LANDS = [], BATCHES = [], CHAIN = null, STAGES = null, STATS = null;

const ROLE_NAME = {admin:'系统管理员（只读）', farmer:'茶农', processor:'加工商户', logistics:'物流经销商', consumer:'消费者'};
const STAGE_FIELDS = {
  plant:[['fertilize_record','施肥记录'],['weed_record','除草记录'],['pest_record','病虫害防治记录'],['pick_person','采摘人员']],
  process:[['process_time','加工时间'],['fry_craft','炒制工艺'],['equipment','加工设备'],['process_person','加工人员'],['remark','生产备注']],
  logistics:[['in_time','入库时间'],['storage_temp','仓储温度'],['storage_humidity','仓储湿度'],['vehicle','运输车辆'],['transfer_node','中转节点'],['circulate_time','流通时间'],['dealer_info','经销商信息'],['store_name','终端门店'],['sale_time','销售时间']]
};
const STAGE_TITLE = {plant:'① 种植农事数据录入', process:'② 加工炒制数据录入', logistics:'③ 仓储物流与销售数据录入'};
const STAGE_ROLE = {plant:'茶农', process:'加工商户', logistics:'物流人员 / 管理员'};

function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
function toast(msg,bad=false){const t=$('toast');t.textContent=msg;t.className='toast'+(bad?' bad':'');t.style.display='block';clearTimeout(t._h);t._h=setTimeout(()=>t.style.display='none',3600);}
function openModal(title,html){$('modalTitle').textContent=title;$('modalBody').innerHTML=html;$('modal').classList.add('show');}
function closeModal(){$('modal').classList.remove('show');}
$('modal').addEventListener('click',e=>{if(e.target===$('modal'))closeModal();});
async function api(path,opts={}){
  const headers=Object.assign({'Content-Type':'application/json'},opts.headers||{});
  if(TOKEN) headers['Authorization']='Bearer '+TOKEN;
  const r=await fetch(path,Object.assign({},opts,{headers}));
  const j=await r.json().catch(()=>({ok:false,error:'服务响应异常'}));
  if(!r.ok||!j.ok) throw new Error(j.error||('请求失败 '+r.status));
  return j.data;
}
function fmtTime(ts){if(!ts)return '-';const d=typeof ts==='number'?new Date(ts*1000):new Date(ts);return isNaN(d.getTime())?'-':d.toLocaleString('zh-CN');}

/* ---------- 登录与导航 ---------- */
document.querySelectorAll('.account-chip').forEach(b=>b.onclick=()=>{$('loginUser').value=b.dataset.u;$('loginPwd').value='123456';});
$('tabLogin').onclick=()=>{$('tabLogin').classList.add('active');$('tabRegister').classList.remove('active');$('loginForm').style.display='block';$('registerForm').style.display='none';};
$('tabRegister').onclick=()=>{$('tabRegister').classList.add('active');$('tabLogin').classList.remove('active');$('registerForm').style.display='block';$('loginForm').style.display='none';};
$('btnLogin').onclick=async()=>{
  try{
    const d=await api('/api/login',{method:'POST',body:JSON.stringify({username:$('loginUser').value.trim(),password:$('loginPwd').value})});
    TOKEN=d.token;USER=d.user;localStorage.setItem('teatrace_token',TOKEN);enterApp();
  }catch(e){toast(e.message,true);}
};
$('btnRegister').onclick=async()=>{
  try{
    const payload={username:$('regUser').value.trim(),password:$('regPwd').value,
      role:$('regRole').value,region:$('regRegion').value.trim(),contact:$('regContact').value.trim()};
    await api('/api/register',{method:'POST',body:JSON.stringify(payload)});
    const d=await api('/api/login',{method:'POST',body:JSON.stringify({username:payload.username,password:payload.password})});
    TOKEN=d.token;USER=d.user;localStorage.setItem('teatrace_token',TOKEN);
    toast('注册成功，已自动登录，您现在拥有审核权');
    $('regPwd').value='';enterApp();
  }catch(e){toast(e.message,true);}
};
$('btnLogout').onclick=()=>{localStorage.removeItem('teatrace_token');TOKEN='';USER=null;$('appView').style.display='none';$('loginView').style.display='flex';};
async function enterApp(){
  $('loginView').style.display='none';$('appView').style.display='flex';
  $('footUser').textContent=USER.username;$('footRole').textContent=ROLE_NAME[USER.role]||USER.role;
  $('landSubmitCard').style.display=USER.role==='farmer'?'block':'none';
  $('batchCreateCard').style.display=USER.role==='farmer'?'block':'none';
  $('entryStage').value={farmer:'plant',processor:'process',logistics:'logistics'}[USER.role]||'plant';
  await loadAll();
}
document.querySelectorAll('.nav-item[data-page]').forEach(b=>b.onclick=()=>{
  document.querySelectorAll('.nav-item').forEach(x=>x.classList.remove('active'));
  document.querySelectorAll('.page').forEach(x=>x.classList.remove('active'));
  b.classList.add('active');$('page-'+b.dataset.page).classList.add('active');
  $('pageTitle').textContent=b.querySelector('.nt').textContent;$('crumb').textContent=$('pageTitle').textContent;
  if(b.dataset.page==='overview')renderOverview(STATS);
  if(b.dataset.page==='entry')renderEntry();
  if(b.dataset.page==='chain')renderChain();
  if(b.dataset.page==='admin')renderAdmin();
});
async function loadAll(){
  try{
    const [dash,lands,batches,chain]=await Promise.all([api('/api/dashboard'),api('/api/lands'),api('/api/batches'),api('/api/chain')]);
    USER=dash.user;STATS=dash.stats;LANDS=lands;BATCHES=batches;CHAIN=chain;
    renderOverview(dash.stats);renderLands();renderBatches();renderSelects();renderEntry();renderChain();renderAdmin();
  }catch(e){toast(e.message,true);}
}

/* ---------- 概览 ---------- */
function renderOverview(stats){
  const s=stats||{};
  $('topChainStatus').textContent=CHAIN?`联盟链在线 · ${CHAIN.nodes.length} 节点 · ${CHAIN.block_count} 区块`:'联盟链在线';
  const cards=[['注册用户',s.users],['茶园地块',s.lands],['待审核地块',s.pending_lands],
    ['茶叶批次',s.batches],['已上链存证',s.uploaded],['链上区块',CHAIN?CHAIN.block_count:0]];
  $('overviewStats').innerHTML=cards.map(([l,n])=>`<div class="stat"><div class="num">${n??0}</div><div class="label">${l}</div></div>`).join('');
  const ok=CHAIN&&CHAIN.chain_valid;
  $('overviewChainBanner').innerHTML=ok
    ? '<div class="banner ok"><span class="big">✓</span>链完整性校验通过：区块哈希与前序哈希逐块匹配，共识节点正常，存证数据可信。</div>'
    : `<div class="banner bad"><span class="big">✕</span>链完整性校验异常：${esc((CHAIN&&CHAIN.issues||[]).join('；'))}</div>`;
  $('nodeList').innerHTML=(CHAIN?CHAIN.nodes:[]).map(n=>`<div class="node"><span class="dot"></span><div><b>${esc(n.name)}</b><span class="mono">${esc(n.address.slice(0,14))}…</span></div></div>`).join('');
  renderStageChart();renderUploadChart();
}
function renderStageChart(){
  const total=Math.max(BATCHES.length,1);
  const donePlant=BATCHES.filter(b=>true).length; // 由环节进度接口补充，先显示基础统计
  const uploaded=BATCHES.filter(b=>b.batch_status==='uploaded').length;
  const pct=Math.round(uploaded/total*100);
  const r=38,c=2*Math.PI*r;
  $('stageChart').innerHTML=`<div style="display:flex;align-items:center;gap:20px;flex-wrap:wrap">
    <svg width="110" height="110" viewBox="0 0 110 110"><circle cx="55" cy="55" r="${r}" fill="none" stroke="#e5eee9" stroke-width="10"/>
    <circle cx="55" cy="55" r="${r}" fill="none" stroke="#1f6b4b" stroke-width="10" stroke-linecap="round" stroke-dasharray="${(c*pct/100).toFixed(1)} ${c.toFixed(1)}" transform="rotate(-90 55 55)"/>
    <text x="55" y="60" text-anchor="middle" font-size="20" font-weight="700" fill="#123f2d">${pct}%</text></svg>
    <div style="flex:1;min-width:180px">
      <p class="hint">已上链批次 <b>${uploaded}</b> / 总批次 <b>${BATCHES.length}</b></p>
      <div class="progress" style="margin:8px 0"><i style="width:${pct}%"></i></div>
      <p class="hint">待审核地块：<b>${LANDS.filter(l=>l.audit_status===0).length}</b> 处　·　已锁定地块：<b>${LANDS.filter(l=>l.is_lock).length}</b> 处</p>
      <p class="hint">每个已上链批次均对应一条 SHA-256 数字指纹与区块记录。</p>
    </div></div>`;
  void donePlant;
}
function renderUploadChart(){
  const items=BATCHES.slice(0,6);
  const max=Math.max(items.length,1);
  const bars=items.map((b,i)=>{
    const h=56+((i*29)%40);
    return `<div style="flex:1;text-align:center"><div style="height:96px;display:flex;align-items:flex-end;justify-content:center">
      <div style="width:34px;height:${h}px;border-radius:6px 6px 0 0;background:${b.batch_status==='uploaded'?'linear-gradient(180deg,#2d8059,#1f6b4b)':'#cdd9d2'}" title="${esc(b.batch_id)}"></div></div>
      <div style="font-size:10px;color:var(--muted);margin-top:4px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(b.batch_id.slice(-6))}</div>
      <div style="font-size:10px;color:${b.batch_status==='uploaded'?'var(--green)':'var(--amber)'}">${b.batch_status==='uploaded'?'已上链':'待上链'}</div></div>`;
  }).join('');
  $('uploadChart').innerHTML=items.length?`<div style="display:flex;gap:8px;align-items:flex-end">${bars}</div>`:'<p class="hint">暂无批次数据</p>';
  void max;
}

/* ---------- 茶园源头管控 ---------- */
function renderLands(){
  $('landCount').textContent=`共 ${LANDS.length} 处 · 待审核 ${LANDS.filter(l=>l.audit_status===0).length} 处`;
  if(!LANDS.length){$('landTable').innerHTML='<div class="empty"><span class="emoji">🌱</span>暂无茶园地块，请先在上方提交</div>';return;}
  $('landTable').innerHTML=`<div class="table-wrap"><table><thead><tr><th>唯一地块编码</th><th>产地村镇</th><th>海拔 / 面积</th><th>茶树品种</th><th>资质附件</th><th>审核状态</th><th>操作</th></tr></thead><tbody>`+
    LANDS.map(l=>`<tr>
      <td class="mono"><b>${esc(l.land_code)}</b></td><td>${esc(l.origin_village)}</td>
      <td>${l.altitude} m / ${l.land_area} 亩</td><td>${esc(l.tea_variety)}</td><td>${esc(l.cert_file||'-')}</td>
      <td>${l.audit_status===1?'<span class="tag ok">✓ 已审核 · 产地锁定</span>':l.audit_status===2?'<span class="tag bad">已驳回</span>':'<span class="tag warn">待审核</span>'}${l.auditor?`<div class="hint">审核人：${esc(l.auditor)}</div>`:''}</td>
      <td>${l.audit_status===0
        ?`<button class="btn sm" onclick="auditLand(${l.id},1)">审核通过</button> <button class="btn sm danger" onclick="auditLand(${l.id},2)">驳回</button> <button class="btn sm ghost" onclick="showLand(${l.id})">详情</button>`
        :`<button class="btn sm ghost" onclick="showLand(${l.id})">详情</button>`}</td></tr>`).join('')+'</tbody></table></div>';
}
window.showLand=id=>{
  const l=LANDS.find(x=>x.id===id);if(!l)return;
  openModal('茶园地块详情',`<div class="kv"><div class="k">地块编码</div><div class="mono">${esc(l.land_code)}</div>
    <div class="k">产地村镇</div><div>${esc(l.origin_village)}</div><div class="k">海拔</div><div>${l.altitude} 米</div>
    <div class="k">种植面积</div><div>${l.land_area} 亩</div><div class="k">茶树品种</div><div>${esc(l.tea_variety)}</div>
    <div class="k">资质附件</div><div>${esc(l.cert_file||'-')}</div><div class="k">产地锁定</div><div>${l.is_lock?'<span class="tag ok">已锁定，禁止修改</span>':'<span class="tag warn">未锁定</span>'}</div>
    <div class="k">审核状态</div><div>${l.audit_status===1?'通过':l.audit_status===2?'驳回':'待审核'}</div>
    <div class="k">审核人</div><div>${esc(l.auditor||'待审核')}</div></div>`);
};
window.auditLand=async(id,status)=>{
  try{await api('/api/lands/'+id+'/audit',{method:'POST',body:JSON.stringify({status,reason:status===2?'资质材料不完整':''})});
    toast(status===1?'审核通过，地块产地已永久锁定':'已驳回该地块申请');await loadAll();}
  catch(e){toast(e.message,true);}
};
$('btnSubmitLand').onclick=async()=>{
  try{
    const d=await api('/api/lands',{method:'POST',body:JSON.stringify({
      origin_village:$('landVillage').value.trim(),altitude:parseFloat($('landAltitude').value)||0,
      land_area:parseFloat($('landArea').value)||0,tea_variety:$('landVariety').value.trim(),cert_file:$('landCert').value.trim()
    })});toast('提交成功，地块编码：'+d.land_code+'（等待管理员审核）');
    $('landVillage').value='';await loadAll();
  }catch(e){toast(e.message,true);}
};

/* ---------- 批次与上链 ---------- */
function approvedLands(){return LANDS.filter(l=>l.audit_status===1&&l.is_lock);}
function renderSelects(){
  $('batchLand').innerHTML=approvedLands().map(l=>`<option value="${l.id}">${esc(l.land_code)} · ${esc(l.origin_village)}</option>`).join('')||'<option value="">请先审核通过茶园地块</option>';
  const bopts=BATCHES.map(b=>`<option value="${esc(b.batch_id)}">${esc(b.batch_id)} · ${esc(b.tea_category)}</option>`).join('');
  ['entryBatch','verifyBatch'].forEach(id=>$(id).innerHTML=bopts||'<option value="">暂无批次</option>');
}
function renderBatches(){
  $('batchCount').textContent=`共 ${BATCHES.length} 个批次 · 已上链 ${BATCHES.filter(b=>b.batch_status==='uploaded').length} 个`;
  if(!BATCHES.length){$('batchTable').innerHTML='<div class="empty"><span class="emoji">▤</span>暂无茶叶批次</div>';return;}
  $('batchTable').innerHTML=`<div class="table-wrap"><table><thead><tr><th>批次 ID</th><th>茶叶品类 / 采摘时间</th><th>存证状态</th><th>溯源二维码</th><th>操作</th></tr></thead><tbody>`+
    BATCHES.map(b=>`<tr><td class="mono"><b>${esc(b.batch_id)}</b></td>
      <td>${esc(b.tea_category)}<div class="hint">${esc(b.pick_time)} · 预估 ${b.est_yield} kg</div></td>
      <td>${b.batch_status==='uploaded'?'<span class="tag ok">✓ 已上链存证</span>':'<span class="tag warn">待上链</span>'}</td>
      <td><button class="btn sm ghost" onclick="showQR('${esc(b.batch_id)}')">查看二维码</button></td>
      <td><div style="display:flex;gap:6px;flex-wrap:wrap">
        <button class="btn sm" onclick="uploadChain('${esc(b.batch_id)}')" ${b.batch_status==='uploaded'?'disabled':''}>上链存证</button>
        <button class="btn sm ghost" onclick="goVerify('${esc(b.batch_id)}')">核验</button></div></td></tr>`).join('')+'</tbody></table></div>';
}
window.showQR=bid=>{
  const b=BATCHES.find(x=>x.batch_id===bid);if(!b)return;
  const url=location.origin+'/trace/'+b.qr_token;
  openModal('批次溯源二维码',`<div style="text-align:center">
    <img class="qr-img" style="margin:0 auto 12px" src="/api/qr/${encodeURIComponent(bid)}.png?token=${encodeURIComponent(TOKEN)}" alt="溯源二维码">
    <p class="hint">批次：<b>${esc(b.batch_id)}</b> · ${esc(b.tea_category)}</p>
    <p class="hint">扫码访问：<a href="/trace/${encodeURIComponent(b.qr_token)}" target="_blank">${esc(url)}</a></p>
    <a class="btn sm" href="/api/qr/${encodeURIComponent(bid)}.png?token=${encodeURIComponent(TOKEN)}" download="${esc(bid)}.png">下载二维码 PNG</a></div>`);
};
window.uploadChain=async bid=>{
  try{const r=await api('/api/chain/upload',{method:'POST',body:JSON.stringify({batch_id:bid})});
    toast('上链成功！交易哈希 '+r.tx_hash.slice(0,16)+'…');await loadAll();}
  catch(e){toast(e.message,true);}
};
window.goVerify=bid=>{document.querySelector('[data-page="verify"]').click();$('verifyBatch').value=bid;runVerify();};
$('btnCreateBatch').onclick=async()=>{
  try{
    const d=await api('/api/batches',{method:'POST',body:JSON.stringify({
      land_id:parseInt($('batchLand').value),pick_time:$('batchPick').value.trim(),
      tea_category:$('batchCategory').value.trim(),est_yield:parseFloat($('batchYield').value)||0
    })});toast('批次创建成功：'+d.batch_id);await loadAll();
  }catch(e){toast(e.message,true);}
};

/* ---------- 全流程数据录入 ---------- */
async function renderEntry(){
  const bid=$('entryBatch').value;
  if(!bid){$('stageStepper').innerHTML='';$('entryForm').innerHTML='<div class="empty">请先创建茶叶批次</div>';return;}
  try{
    STAGES=await api('/api/batches/'+encodeURIComponent(bid)+'/stages');
    const c=STAGES.completed;
    const steps=[['plant','种植农事'],['process','加工炒制'],['logistics','仓储物流与销售']];
    const count=steps.filter(([k])=>c[k]).length;
    $('stageStepper').innerHTML=steps.map(([k,label],i)=>`<div class="step ${c[k]?'done':i===0?'active':''}"><div class="circle">${c[k]?'✓':i+1}</div><div class="st">${label}</div></div>`).join('')
      +`<div class="step ${count===3?'done':''}"><div class="circle">${count===3?'✓':'4'}</div><div class="st">哈希上链存证</div></div>`;
    $('stageProgress').style.width=Math.round(count/3*100)+'%';
    $('stageProgressText').textContent=`已录入 ${count}/3 个环节数据${count===3?'，可执行 SHA-256 指纹上链存证':''}`;
    renderEntryForm();
  }catch(e){toast(e.message,true);}
}
function renderEntryForm(){
  const stage=$('entryStage').value;
  const data=STAGES?(stage==='plant'?STAGES.plant_data:stage==='process'?STAGES.process_data:STAGES.logistics_data):{};
  $('entryFormTitle').textContent=STAGE_TITLE[stage];
  $('entryRoleTag').textContent='允许角色：'+STAGE_ROLE[stage];
  const canEdit=USER&&((stage==='plant'&&USER.role==='farmer')||(stage==='process'&&USER.role==='processor')||(stage==='logistics'&&USER.role==='logistics'));
  $('entryForm').innerHTML='<div class="grid2">'+STAGE_FIELDS[stage].map(([k,l])=>
    `<div class="field"><label>${l}</label><input id="f_${k}" value="${esc(data[k]||'')}" ${canEdit?'':'disabled'}></div>`).join('')+
    `</div><div style="display:flex;gap:10px;align-items:center">${canEdit
      ?`<button class="btn" id="btnSaveEntry">保存${esc(STAGE_TITLE[stage].slice(2))}数据</button>`
      :'<span class="tag warn">当前角色仅可查看，无权修改业务数据</span>'}
    <span class="hint">保存后重新计算哈希时需重新上链，否则扫码核验会提示篡改</span></div>`;
  if(canEdit)$('btnSaveEntry').onclick=async()=>{
    const payload={};STAGE_FIELDS[stage].forEach(([k])=>payload[k]=$('f_'+k).value.trim());
    try{await api('/api/trace/'+$('entryBatch').value+'/'+stage,{method:'POST',body:JSON.stringify(payload)});
      toast('数据已保存至数据库');renderEntry();}
    catch(e){toast(e.message,true);}
  };
}
$('entryStage').onchange=renderEntryForm;
$('entryBatch').onchange=renderEntry;
$('btnRefreshStages').onclick=renderEntry;

/* ---------- 真伪核验 ---------- */
$('btnVerify').onclick=runVerify;
$('btnOpenScan').onclick=()=>{
  const b=BATCHES.find(x=>x.batch_id===$('verifyBatch').value);
  if(b)window.open('/trace/'+b.qr_token,'_blank');
};
async function runVerify(){
  const bid=$('verifyBatch').value;if(!bid){toast('请选择批次',true);return;}
  try{const r=await api('/api/verify/'+encodeURIComponent(bid));renderTraceResult(r);}
  catch(e){toast(e.message,true);}
}
function renderTraceResult(r){
  const banner=r.verified
    ? `<div class="banner ok"><span class="big">✓</span><div><b>${esc(r.message)}</b><div style="font-weight:400;font-size:12.5px">本地重算 SHA-256 与链上固化哈希完全一致，溯源数据可信</div></div></div>`
    : `<div class="banner bad"><span class="big">✕</span><div><b>${esc(r.message)}</b><div style="font-weight:400;font-size:12.5px">本地原始数据与链上哈希不一致，已触发防篡改异常预警</div></div></div>`;
  const eq=r.local_hash===r.chain_hash;
  $('verifyResult').innerHTML=banner+
    `<div class="hash-compare ${eq?'':'bad'}">
      <div class="hash-box"><div class="t">本地数据库重算 SHA-256</div><div class="v">${esc(r.local_hash)}</div></div>
      <div class="hash-eq">${eq?'=':'≠'}</div>
      <div class="hash-box"><div class="t">联盟链上固化 SHA-256</div><div class="v">${esc(r.chain_hash||'未上链存证')}</div></div>
    </div>`+traceDetailHTML(r);
}
function traceDetailHTML(r){
  const row=(k,v)=>`<div class="k">${k}</div><div>${esc(v||'-')}</div>`;
  const rawRow=(k,v)=>`<div class="k">${k}</div><div>${v||'-'}</div>`;
  return `<div class="grid2">
    <div class="card"><div class="card-head"><h3>源头与批次信息</h3></div><div class="kv">
      ${row('批次 ID',r.batch.batch_id)}${row('地块编码',r.land.land_code)}${row('产地村镇',r.land.origin_village)}
      ${row('海拔 / 面积',r.land.altitude+' m / '+r.land.land_area+' 亩')}${row('茶树品种',r.land.tea_variety)}
      ${row('茶叶品类',r.batch.tea_category)}${row('采摘时间',r.batch.pick_time)}${row('预估产量',r.batch.est_yield+' kg')}
    </div></div>
    <div class="card"><div class="card-head"><h3>链上存证凭证</h3></div><div class="kv">
      ${row('智能合约地址',r.chain_record?r.chain_record.contract_address:'-')}
      ${row('上链交易哈希',r.chain_record?r.chain_record.tx_hash:'-')}
      ${row('上链时间戳',r.chain_record?fmtTime(r.chain_record.block_time):'-')}
      ${row('链完整性',r.chain_healthy?'✓ 校验通过':'✕ 校验异常')}
      ${rawRow('溯源二维码',`<a href="/trace/${encodeURIComponent(r.batch.qr_token)}" target="_blank">打开消费者扫码页 ↗</a>`)}
    </div></div></div>
    <div class="card"><div class="card-head"><h3>全生命周期溯源链路</h3></div><div class="timeline">
      <div class="tl-item"><h4>① 种植农事</h4><div class="kv">
        ${row('施肥记录',r.plant.fertilize_record)}${row('除草记录',r.plant.weed_record)}
        ${row('病虫害防治',r.plant.pest_record)}${row('采摘人员',r.plant.pick_person)}</div></div>
      <div class="tl-item"><h4>② 加工炒制</h4><div class="kv">
        ${row('加工时间',r.process.process_time)}${row('炒制工艺',r.process.fry_craft)}
        ${row('加工设备',r.process.equipment)}${row('加工人员',r.process.process_person)}${row('备注',r.process.remark)}</div></div>
      <div class="tl-item"><h4>③ 仓储物流与销售</h4><div class="kv">
        ${row('入库时间',r.logistics.in_time)}${row('仓储温度',r.logistics.storage_temp)}${row('仓储湿度',r.logistics.storage_humidity)}
        ${row('运输车辆',r.logistics.vehicle)}${row('中转节点',r.logistics.transfer_node)}${row('流通时间',r.logistics.circulate_time)}
        ${row('经销商',r.logistics.dealer_info)}${row('终端门店',r.logistics.store_name)}${row('销售时间',r.logistics.sale_time)}</div></div>
    </div></div>`;
}

/* ---------- 联盟链账本 ---------- */
function renderChain(){
  if(!CHAIN)return;
  $('contractAddr').textContent='合约地址：'+CHAIN.contract_address;
  $('chainSummary').innerHTML=[
    ['区块总数',CHAIN.block_count],['共识节点',CHAIN.nodes.length],
    ['共识阈值',CHAIN.quorum+'/'+CHAIN.nodes.length],['存证批次',Math.max(CHAIN.block_count-1,0)]
  ].map(([l,n])=>`<div class="stat"><div class="num">${n}</div><div class="label">${l}</div></div>`).join('');
  $('chainValidBanner').innerHTML=CHAIN.chain_valid
    ?'<div class="banner ok"><span class="big">✓</span>链式哈希完整性校验通过：所有区块的前序哈希、区块哈希与共识投票均有效。</div>'
    :`<div class="banner bad"><span class="big">✕</span>链完整性异常：${esc(CHAIN.issues.join('；'))}</div>`;
  $('chainNodes').innerHTML=CHAIN.nodes.map(n=>`<div class="node"><span class="dot"></span><div><b>${esc(n.name)}</b><span>${esc(n.role)}</span><div class="mono">${esc(n.address)}</div></div></div>`).join('');
  $('blockTable').innerHTML=`<div class="table-wrap"><table><thead><tr><th>区块高度</th><th>存证批次</th><th>区块哈希</th><th>前序哈希</th><th>共识投票</th><th>出块时间</th><th>详情</th></tr></thead><tbody>`+
    CHAIN.blocks.slice().reverse().map(b=>`<tr>
      <td><b>#${b.index}</b>${b.index===0?' <span class="tag tea">创世块</span>':''}</td>
      <td class="mono">${esc(b.tx.batch_id)}</td><td class="mono">${esc(b.hash.slice(0,20))}…</td>
      <td class="mono">${esc(b.prev_hash.slice(0,16))}…</td><td><span class="tag ok">${b.approvals.length}/${CHAIN.nodes.length} 通过</span></td>
      <td>${fmtTime(b.timestamp)}</td><td><button class="btn sm ghost" onclick="showBlock(${b.index})">查看</button></td></tr>`).join('')+'</tbody></table></div>';
}
window.showBlock=idx=>{
  const b=CHAIN.blocks.find(x=>x.index===idx);if(!b)return;
  openModal('区块 #'+b.index+' 详情',`<div class="kv">
    <div class="k">区块高度</div><div>${b.index}</div><div class="k">出块时间</div><div>${fmtTime(b.timestamp)}</div>
    <div class="k">存证批次</div><div class="mono">${esc(b.tx.batch_id)}</div>
    <div class="k">数据指纹</div><div class="mono">${esc(b.tx.hash_data)}</div>
    <div class="k">操作人</div><div>${esc(b.tx.operator)}</div>
    <div class="k">交易哈希</div><div class="mono">${esc(b.tx_hash)}</div>
    <div class="k">前序哈希</div><div class="mono">${esc(b.prev_hash)}</div>
    <div class="k">本块哈希</div><div class="mono">${esc(b.hash)}</div>
    <div class="k">共识节点</div><div>${b.approvals.map(esc).join('、')}</div></div>`);
};

/* ---------- 公共监督与审核（只读） ---------- */
async function renderAdmin(){
  try{
    const [st,users,audits]=await Promise.all([api('/api/stats'),api('/api/admin/users'),api('/api/public/audits')]);
    $('adminStats').innerHTML=`<div class="stat-grid">
      <div class="stat"><div class="num">${st.users}</div><div class="label">注册用户</div></div>
      <div class="stat"><div class="num">${st.lands}</div><div class="label">茶园地块</div></div>
      <div class="stat"><div class="num">${st.pending_lands}</div><div class="label">待审核地块</div></div>
      <div class="stat"><div class="num">${st.uploaded}</div><div class="label">已上链批次</div></div>
      <div class="stat ${st.anomalies.length?'alert':''}"><div class="num">${st.anomalies.length}</div><div class="label">异常预警批次</div></div>
    </div>`+(st.anomalies.length
      ?`<div class="banner bad"><span class="big">⚠</span>检测到数据篡改异常批次：<b>${st.anomalies.map(esc).join('、')}</b>，请核查数据库与链上哈希。</div>`
      :'<div class="banner ok"><span class="big">✓</span>当前全部已上链批次哈希比对一致，无异常预警。</div>');
    $('adminUsers').innerHTML=`<div class="table-wrap"><table><thead><tr><th>ID</th><th>账号</th><th>角色</th><th>所属产区</th><th>联系方式</th><th>状态</th></tr></thead><tbody>`+
      users.map(u=>`<tr><td>${u.id}</td><td><b>${esc(u.username)}</b></td><td><span class="tag info">${esc(ROLE_NAME[u.role]||u.role)}</span></td>
        <td>${esc(u.region||'-')}</td><td>${esc(u.contact||'-')}</td><td>${u.audit_status===1?'<span class="tag ok">正常</span>':'<span class="tag warn">待审核/驳回</span>'}</td></tr>`).join('')+'</tbody></table></div>';
    $('auditList').innerHTML=audits.length
      ?`<div class="audit-list">${audits.map(a=>`<div class="audit-item"><span class="who">${esc(a.reviewer)}</span>
          <span class="tag ${a.result==='pass'?'ok':'bad'}">${a.result==='pass'?'核验通过':'存疑举报'}</span>
          <span class="hint">${esc(ROLE_NAME[a.role]||a.role||'消费者')} · ${esc(a.batch_id)} · ${fmtTime(a.created_at)}</span>
          ${a.opinion?`<div class="hint">意见：${esc(a.opinion)}</div>`:''}</div>`).join('')}</div>`
      :'<p class="hint">暂无审核记录，可在消费者扫码页或溯源核验后提交审核意见。</p>';
  }catch(e){toast(e.message,true);}
}
$('btnRefreshAdmin').onclick=renderAdmin;

if(TOKEN){
  api('/api/me').then(d=>{USER=d;enterApp();}).catch(()=>{localStorage.removeItem('teatrace_token');TOKEN='';});
}
