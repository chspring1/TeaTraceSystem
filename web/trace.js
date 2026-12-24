function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
const row=(k,v)=>`<div class="k">${k}</div><div>${esc(v||'-')}</div>`;
function fmtTime(ts){if(!ts)return '-';const d=typeof ts==='number'?new Date(ts*1000):new Date(ts);return isNaN(d.getTime())?'-':d.toLocaleString('zh-CN');}

async function main(){
  const token=location.pathname.split('/').pop();
  try{
    const r=await fetch('/api/public/verify/'+encodeURIComponent(token));
    const j=await r.json();
    if(!j.ok) throw new Error(j.error||'未找到该溯源信息');
    const d=j.data;
    const ok=d.verified;
    document.getElementById('seal').innerHTML=ok
      ? '<div style="width:76px;height:76px;border-radius:50%;border:3px solid #a7e6c4;background:rgba(255,255,255,.16);display:flex;flex-direction:column;align-items:center;justify-content:center;font-size:28px">✓<span style="font-size:11px;letter-spacing:1px">核验通过</span></div>'
      : '<div style="width:76px;height:76px;border-radius:50%;border:3px solid #ffb8b0;background:rgba(192,57,43,.45);display:flex;flex-direction:column;align-items:center;justify-content:center;font-size:28px">✕<span style="font-size:11px;letter-spacing:1px">异常预警</span></div>';
    const banner=ok
      ? `<div class="banner ok"><span class="big">✓</span><div><b>${esc(d.message)}</b><div style="font-weight:400;font-size:12.5px">本地重算 SHA-256 与链上固化哈希一致，溯源信息真实可信</div></div></div>`
      : `<div class="banner bad"><span class="big">⚠</span><div><b>${esc(d.message)}</b><div style="font-weight:400;font-size:12.5px">数据库原始信息已被改动，与链上存证哈希不一致，请勿采信本页溯源数据！</div></div></div>`;
    const eq=d.local_hash===d.chain_hash;
    document.getElementById('result').innerHTML=banner+
      `<div class="stat-grid">
        <div class="stat"><div class="num" style="font-size:18px">${esc(d.batch.tea_category)}</div><div class="label">茶叶品类</div></div>
        <div class="stat"><div class="num" style="font-size:17px">${esc(d.land.land_code)}</div><div class="label">唯一茶园地块编码</div></div>
        <div class="stat"><div class="num">${d.chain_healthy?'✓':'✕'}</div><div class="label">联盟链完整性</div></div>
      </div>
      <div class="card"><div class="card-head"><h3>产品与茶园源头</h3><span class="tag tea">产地源头已锁定</span></div><div class="kv">
        ${row('茶叶品类',d.batch.tea_category)}${row('批次编号',d.batch.batch_id)}
        ${row('产地村镇',d.land.origin_village)}${row('茶园地块编码',d.land.land_code)}
        ${row('海拔 / 面积',d.land.altitude+' m / '+d.land.land_area+' 亩')}${row('茶树品种',d.land.tea_variety)}
        ${row('采摘时间',d.batch.pick_time)}${row('预估产量',d.batch.est_yield+' kg')}
      </div></div>
      <div class="card"><div class="card-head"><h3>全生命周期溯源链路</h3><span class="hint">由各角色分环节录入并固化存证</span></div><div class="timeline">
        <div class="tl-item"><h4>① 种植农事（茶农）</h4><div class="kv">
          ${row('施肥记录',d.plant.fertilize_record)}${row('除草记录',d.plant.weed_record)}
          ${row('病虫害防治',d.plant.pest_record)}${row('采摘人员',d.plant.pick_person)}</div></div>
        <div class="tl-item"><h4>② 加工炒制（加工商户）</h4><div class="kv">
          ${row('加工时间',d.process.process_time)}${row('炒制工艺',d.process.fry_craft)}
          ${row('加工设备',d.process.equipment)}${row('加工人员',d.process.process_person)}${row('生产备注',d.process.remark)}</div></div>
        <div class="tl-item"><h4>③ 仓储 · 物流 · 销售</h4><div class="kv">
          ${row('入库时间',d.logistics.in_time)}${row('仓储温度',d.logistics.storage_temp)}${row('仓储湿度',d.logistics.storage_humidity)}
          ${row('运输车辆',d.logistics.vehicle)}${row('中转节点',d.logistics.transfer_node)}${row('流通时间',d.logistics.circulate_time)}
          ${row('经销商',d.logistics.dealer_info)}${row('终端门店',d.logistics.store_name)}${row('销售时间',d.logistics.sale_time)}</div></div>
      </div></div>
      <div class="card"><div class="card-head"><h3>区块链存证校验</h3><span class="tag ${ok?'ok':'bad'}">${ok?'哈希一致':'哈希不一致'}</span></div>
        <div class="hash-compare ${eq?'':'bad'}">
          <div class="hash-box"><div class="t">本地重算 SHA-256 数字指纹</div><div class="v">${esc(d.local_hash)}</div></div>
          <div class="hash-eq">${eq?'=':'≠'}</div>
          <div class="hash-box"><div class="t">链上固化 SHA-256 数字指纹</div><div class="v">${esc(d.chain_hash||'未上链')}</div></div>
        </div>
        <div class="kv">
          ${row('智能合约地址',d.chain_record?d.chain_record.contract_address:'-')}
          ${row('上链交易哈希',d.chain_record?d.chain_record.tx_hash:'-')}
          ${row('上链时间',d.chain_record?fmtTime(d.chain_record.block_time):'-')}
          ${row('链完整性校验',d.chain_healthy?'✓ 通过':'✕ 异常')}
        </div>
      </div>
      <div class="card"><div class="card-head"><h3>消费者 / 用户审核</h3><span class="tag info">所有用户与消费者均有权审核 · 不改动原始数据</span></div>
        <p class="hint">核验后可提交审核结论与意见，审核记录公开可查；管理员仅可查看，无权修改任何业务数据。</p>
        <div class="audit-box">
          <h4>提交审核意见</h4>
          <div class="grid3">
            <div class="field"><label>审核人 <span class="req">*</span></label><input id="auditReviewer" placeholder="姓名或昵称"></div>
            <div class="field"><label>审核结论</label><select id="auditResult">
              <option value="pass">核验通过</option><option value="doubt">存疑 / 举报</option>
            </select></div>
            <div class="field"><label>审核意见</label><input id="auditOpinion" placeholder="选填，如：产地与物流信息一致"></div>
          </div>
          <button class="btn" id="btnSubmitAudit">提交审核记录</button>
        </div>
        <div id="auditList"></div>
      </div>`;
    document.getElementById('btnSubmitAudit').onclick=async()=>{
      const reviewer=document.getElementById('auditReviewer').value.trim();
      const result=document.getElementById('auditResult').value;
      const opinion=document.getElementById('auditOpinion').value.trim();
      try{
        const resp=await fetch('/api/public/audits',{method:'POST',headers:{'Content-Type':'application/json'},
          body:JSON.stringify({batch_id:d.batch.batch_id,reviewer,result,opinion})});
        const j=await resp.json();
        if(!j.ok) throw new Error(j.error||'提交失败');
        document.getElementById('auditOpinion').value='';
        await loadAudits(d.batch.batch_id);
        alert('审核记录已提交，感谢参与共同监督');
      }catch(err){alert(err.message);}
    };
    await loadAudits(d.batch.batch_id);
  }catch(e){
    document.getElementById('result').innerHTML=`<div class="banner bad"><span class="big">✕</span>${esc(e.message)}</div>`;
  }
}
async function loadAudits(batchId){
  const box=document.getElementById('auditList');
  if(!box)return;
  try{
    const resp=await fetch('/api/public/audits/'+encodeURIComponent(batchId));
    const j=await resp.json();
    const list=j.ok?j.data:[];
    box.innerHTML=list.length
      ?`<div class="audit-list">${list.map(a=>`<div class="audit-item"><span class="who">${esc(a.reviewer)}</span>
          <span class="tag ${a.result==='pass'?'ok':'bad'}">${a.result==='pass'?'核验通过':'存疑举报'}</span>
          <span class="hint">${esc(a.role==='consumer'?'消费者':a.role||'消费者')} · ${fmtTime(a.created_at)}</span>
          ${a.opinion?`<div class="hint">意见：${esc(a.opinion)}</div>`:''}</div>`).join('')}</div>`
      :'<p class="hint">暂无审核记录，欢迎成为第一位审核人。</p>';
  }catch(e){box.innerHTML='<p class="hint">审核记录加载失败</p>';}
}
main();
