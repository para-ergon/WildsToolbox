// SPDX-License-Identifier: GPL-3.0
'use strict'
const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)]
const esc=x=>String(x??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]))
const paths={
 box:'M3 7l9-4 9 4v11l-9 4-9-4z M3 7l9 4 9-4M12 11v11M8 5l9 4',
 hunter:'M15.8 7a3.8 3.8 0 1 1-7.6 0 3.8 3.8 0 1 1 7.6 0M4 21v-2a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v2',
 gear:'M9 3l3 3 3-3 7 3-2 6-3-1 1 10H6l1-10-3 1-2-6zM8 9l4 3 4-3',
 jewel:'M3 9l4-5h10l4 5-9 12L3 9m0 0h18M9 9l3 12 3-12-3-5z',
 feather:'M3 21 15 9M6 18l1-7 7-7a4.3 4.3 0 0 1 6 6l-7 7zM10 14h6M13 11V5',
 look:'M12 7a2.6 2.6 0 1 0-2.5-3.4M12 7v3L2 17v2h20v-2L12 10',
 records:'M8 4H4v17h16V4h-4M8 2h8v5H8zM8 12h8M8 16h6',
 history:'M3 11a9 9 0 1 1 2 7M3 5v6h6M12 7v6l4 2',
 tree:'M4 4h6v5H4zM14 9h6v5h-6zM14 17h6v5h-6zM7 9v10.5h7M7 11.5h7',
 undo:'M8 4l-6 6 6 6M2 10h12a6 6 0 0 1 6 6v3',redo:'M16 4l6 6-6 6m6-6H10a6 6 0 0 0-6 6v3',
 export:'M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5',open:'M3 18V5h7l2 3h9v3M2 19l3-8h17l-3 8z',
 ok:'M4 12l5 5L20 6',sun:'M17 12a5 5 0 1 1-10 0 5 5 0 1 1 10 0M12 1v3m0 16v3M1 12h3m16 0h3M4 4l2 2m12 12 2 2M4 20l2-2M18 6l2-2',
 moon:'M20.4 15A9 9 0 0 1 9 3.6 9 9 0 1 0 20.4 15Z',
 help:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M9 9a3 3 0 1 1 5 2l-2 2v1m0 3v.1',
 search:'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0m-2 5 6 6',
 plus:'M4 12h16M12 4v16',arrow:'M9 5l7 7-7 7',down:'M6 9l6 6 6-6',
 close:'M5 5l14 14M5 19 19 5',fill:'M12 3v12M7 10l5 5 5-5M3 13l3 7h12l3-7',
 paw:'M6 18q6-16 12 0t-6 1q-6 3-6-1M4 9a1.4 2 0 1 0 .1 0M9 5a1.4 2 0 1 0 .1 0M15 5a1.4 2 0 1 0 .1 0M20 9a1.4 2 0 1 0 .1 0',
}
const icon=(key,size=17)=>'<svg aria-hidden="true" width="'+size+'" height="'+size+'" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" fill="none"><path d="'+paths[key]+'"/></svg>'
const button=(id,txt,ico='',cls='',other='')=>'<button type="button" class="'+cls+'" data-act="'+id+'" '+other+'>'+(ico?icon(ico):'')+txt+'</button>'
const option=(v,t,current='')=>'<option value="'+esc(v)+'" '+(String(current)===String(v)?'selected':'')+'>'+esc(t)+'</option>'
const select=(id,label,values,cur)=>'<select id="'+id+'" aria-label="'+label+'">'+option('',label,cur)+values.map(v=>option(v,v,cur)).join('')+'</select>'
const formTabs=(id,items,sel)=>'<div class="tabset">'+items.map(([k,t])=>button(id+':'+k,t,'',k===sel?'chosen':'','aria-pressed="'+(sel===k)+'"')).join('')+'</div>'
const menu={items:['道具箱','box'],profile:['角色信息','hunter'],gear:['武器与防具','gear'],jewels:['装饰品','jewel'],looks:['猎人外观装备','look'],studio:['外观工坊','feather'],buddy:['随从与护石','paw'],records:['狩猎记录','records'],titles:['猎人称号','jewel'],history:['修改记录','history'],tree:['高级编辑','tree'],help:['使用说明','help'],home:['打开存档','open']}
let state=null,page='home',items=null,db=null,more=null,waiting=false,noticeTimer,renderId=0,selection=new Set(),filtered=[],vlist=null,modalResolve,drag=0
let search='',cat='',monster='',ownership='',batch=99,mode='fill',gearTab='held',branch=[],offset=0,treeFilter='',theme=localStorage.getItem('wildsTheme')||(matchMedia('(prefers-color-scheme:dark)').matches?'dark':'light')
const ctx=()=>state?{rev:state.rev,doc:state.doc,slot:state.slot}:{doc:-1}
const active=()=>state.slots.find(x=>x.doc===state.doc&&x.slot===state.slot)
const hero=()=>state&&state.slot>=0
const $page=$('#page')
function notify(s){let n=$('#notice');clearTimeout(noticeTimer);n.textContent=s;n.hidden=false;noticeTimer=setTimeout(()=>n.hidden=true,2900)}
function ask(title,body,ok='确定',cancel='取消'){
 const m=$('#modal')
 if(m.open)m.close('cancel')
 $('#mt').textContent=title;$('#mc').innerHTML=body
 $('#actions').innerHTML=(cancel?'<button value="cancel" formnovalidate>'+esc(cancel)+'</button>':'')+'<button value="ok" class="primary">'+esc(ok)+'</button>'
 $('#form').onsubmit=e=>{e.preventDefault();m.close(e.submitter?.value||'ok')}
 m.returnValue='';m.showModal();let field=$('#mc input')||$('#mc select');field?.focus();if(field?.select)field.select()
 return new Promise(resolve=>{m.onclose=()=>resolve(m.returnValue==='ok')})
}
function problem(e){console.error(e);return ask('未完成操作','<p>'+esc(e.message||e)+'</p>','知道了','')}
async function call(target,body={},headers={}){
 let r
 try{r=await fetch(target,{method:'POST',headers:{'X-Wilds':'1',...headers},body:body instanceof File?body:JSON.stringify({...ctx(),...body})})}
 catch{throw Error('本机连接已中断。请重新运行荒野工具箱，再打开备份。')}
 if(!r.ok)throw Error((await r.json().catch(()=>({}))).error||'读取失败，请检查文件格式。')
 return target==='export'?await r.blob():await r.json()
}
async function wait(label,fn){
 if(waiting)return
 waiting=true;$('#busyText').textContent=label
 let timeout=setTimeout(()=>$('#busy').hidden=false,130)
 try{return await fn()}finally{clearTimeout(timeout);$('#busy').hidden=true;waiting=false}
}
async function data(name){const r=await fetch(name+'.json');if(!r.ok)throw Error('离线数据读取失败');return r.json()}
async function openFile(file){
 if(!file||waiting)return
 if((state?.dirty||hasDraft())&&!await ask('打开另一份存档','<p>当前修改还在内存中。继续会关闭它并清除修改记录。</p>','放弃并打开'))return
 if(file.size>268435456)throw Error('文件超过 256 MiB，请单独打开角色 BIN。')
 let steam=''
 for(;;){
  try{
   let fresh=await wait('校验文件并读取角色与道具箱…',()=>call('open?name='+encodeURIComponent(file.name),file,{'X-Steam':steam}))
   if(!fresh)return
   state=fresh;more=null;resetStudio();await go(hero()?'items':'tree');return
  }catch(e){
   if(e.message!=='PCID'&&!e.message.includes('SteamID64'))throw e
   if(!await ask('Steam 存档','<p>'+(steam?'校验失败，请核对号码。':'检测到 PC 版存档。')+'请输入原账户 SteamID64，仅用于本机读写。</p><input id="steam" aria-label="SteamID64" required inputmode="numeric" pattern="[0-9]{1,20}" value="'+esc(steam)+'">','继续'))return
   steam=$('#steam').value
  }
 }
}
async function change(req,msg){
 if(waiting)return
 const scroll=$('#viewport')?.scrollTop||0,sy=$('.stack')?.scrollTop||0
 state=await wait('核对修改…',()=>call('change',req))
 if(['gear','look','swap','undo','redo','record','raw','wear','title','dress','npc','dye'].includes(req.op))more=null
 selection.clear();await render(scroll)
 if($('.stack'))$('.stack').scrollTop=sy
 notify(msg||state.history[state.cursor-1]?.text||'已更新')
}
async function save(bin=false){
 if(hasDraft()&&!await applyProfile())return
 const out=await wait('重新打包、校验并复读存档…',()=>call('export',{mode:bin?'bin':''}))
 if(!out)return
 let name=bin?active().file:state.file
 name=name.replace(/\.(zip|bin)$/i,'')+'_'+(state.dirty?'已修改':'副本')+(state.zip&&!bin?'.zip':'.bin')
 const a=document.createElement('a');a.href=URL.createObjectURL(out);a.download=name;document.body.append(a);a.click();a.remove()
 setTimeout(()=>URL.revokeObjectURL(a.href),45000)
 notify('复读通过，已请求下载 '+name)
}
function nav(){
 document.documentElement.dataset.theme=theme
 $('#persona').innerHTML=state?'<select id="slot" aria-label="角色与文件">'+state.slots.map((x,i)=>option(i,(x.slot>=0?'角色 '+(x.slot+1)+' · ':'')+x.name,state.slots.indexOf(active()))).join('')+'</select><small>'+esc(state.platform)+'　'+esc(state.title||active().file)+'</small>':button('open','选择存档','open','flat','style="width:100%"')
 const groups=state?[...(hero()?[['猎人',['items','profile','studio']],['装备与记录',['gear','jewels','looks','buddy','records','titles']]]:[]),['存档',['history','tree']]]:[['开始',['home','help']]]
 $('#nav').innerHTML=groups.map(([title,keys])=>'<div class="group">'+title+'</div>'+keys.map(k=>button('nav:'+k,menu[k][0]+(k==='history'&&state.cursor?'<span class="badge">'+state.cursor+'</span>':''),menu[k][1],page===k?'active':'ghost')).join('')).join('')
 $('#status').innerHTML='<span class="dot"></span>离线运行'+(state?'<br>'+esc(state.file)+'<br>原件保留 · '+(state.dirty?'已改动':'未改动'):' · 1.1')
 $('#support').innerHTML=button('theme',theme==='dark'?'浅色':'深色',theme==='dark'?'sun':'moon','ghost')+button('nav:help','说明','help','ghost')
 $('#heading').innerHTML='<h1>'+menu[page][0]+'</h1>'+(state&&page!=='tree'?'<small class="hide-sm">'+esc(active().name)+'</small>':'')
 $('#top').innerHTML=state?button('open','打开','open','ghost','title="Ctrl + O"')+'<i class="divider"></i>'+button('undo','','undo','ghost square','aria-label="撤销" title="撤销 Ctrl + Z" '+(state.cursor?'':'disabled'))+button('redo','','redo','ghost square','aria-label="重做" title="重做 Ctrl + Y" '+(state.cursor<state.history.length?'':'disabled'))+'<i class="divider"></i>'+button('save',state.zip?'导出 ZIP':'导出 BIN','export','primary','title="导出副本 Ctrl + S"')+(state.zip?button('savebin','','down','square','aria-label="其他导出" title="单独导出当前 BIN"'):'')+button('close','','close','square ghost','title="关闭存档" aria-label="关闭存档"'):'<small>怪物猎人：荒野　/　PS5 · Steam</small>'
}
async function go(k){
 page=k;search=cat=monster=ownership=treeFilter='';gearTab='held';selection.clear();branch=[];offset=0;vlist=null
 await render()
}
function landing(){
 const lines=Array.from({length:19},(_,i)=>'<path d="M-30 '+(5+i*12)+' C90 '+(i*13-170)+' 150 '+(220+i*7)+' 310 '+(105+i*17)+' S610 '+(i*13-170)+' 800 '+(40+i*15)+'"/>').join('')
 $page.innerHTML='<div class="welcome"><div class="landing"><div class="intro"><div><span class="over">怪物猎人：荒野　 /　存档编辑</span><h2>打开你的道具箱</h2><p>选择存档，搜索素材，修改数量后导出副本。</p></div></div><div class="zone" data-act="open"><svg class="art" viewBox="0 0 760 250" preserveAspectRatio="none" fill="none" stroke="currentColor">'+lines+'</svg><span class="accent">'+icon('box',40)+'</span><strong>将 BIN 或 ZIP 拖到这里</strong><small>支持 Garlic SaveMgr 解密包和 Steam 存档</small>'+button('open','浏览文件','open','primary')+'</div><div class="steps"><div><h3>PS5 · 解密备份</h3><p>推荐直接打开 ZIP。导出时会保留原目录、公共档和其他附件，也可以单独编辑 data001Slot.bin。</p></div><div><h3>Steam · 本机处理</h3><p>打开原始 BIN，按提示输入 SteamID64。文件和账号信息只在这台电脑上处理。</p></div></div></div></div>'
}
const colors={BPURPLE:'#8070ce',BROWN:'#b17d55',BLUE:'#427cc9',DPURPLE:'#9252b0',EMERALD:'#279f94',GRAY:'#849398',GREEN:'#519941',IVORY:'#c5a968',LEMON:'#cbad34',MOS:'#889740',ORANGE:'#db8446',PINK:'#da799a',PURPLE:'#a26ab5',RED:'#d95a4e',ROSE:'#d45370',SGREEN:'#46ad7d',SKY:'#519ec5',ULTRAMARINE:'#4860ad',VERMILION:'#cd5844',WHITE:'#94a5aa',YELLOW:'#d7a332'}
const shapes={
 10:'M9 2h6v4h-1v3a7 7 0 1 1-4 0V6H9zM6 13h12M9 16h6M12 13v6',
 43:'M4 6l8-4 8 4-1 10-7 6-7-6zM5 9l7 5 7-5M12 14v7M6 6l6 4 6-4',
 44:'M3 5l4-3 4 3h3l4-3 3 4-3 5 3 7-4 3-5-3-5 3-4-3 3-7zM8 7l4 6 4-6M12 13v5',
 45:'M4 7l6-4 7 3 3 5-3 7-8 4 5-7-2-4-6-1zM8 5l6 4 3 6',
 46:'M3 9l5-5h9l4 5-2 8-7 5-7-5zM4 10l8 4 8-4M8 5l4 9 5-9M12 14v7',
 47:'M3 17L8 9l8-5 5-1-4 9-7 9zM5 14l7 4M13 6L8 16',
 48:'M3 19Q6 5 22 3l-3 6-5 1 4 2-6 3 2 2-8 2-4 3zM5 19L17 7',
 50:'M3 8l9-6 9 6-4 11-5 3-5-3zM4 8l8 10 8-10M12 18V4M6 6l6 5 6-5',
 20:'M3 9l5-6h8l5 6-9 13zM3 9h18M12 3L8 9l4 13 4-13z',
 30:'M4 4l16-2v16L4 22zM8 8l8-1M8 11l8-1M8 15l4-1',
 9:'M3 20Q5 4 21 3q1 14-15 16l-3 3zM5 19L17 7M9 15l1-7M10 14l7-1',
 37:'M5 16C1 9 9 3 17 4l4 4-5 9-7 2zM4 21l4-6M11 8l6 5',
 41:'M4 6l6-3 4 5-2 8 7-4 2 2-4 6-9 1-2-5 3-6z',
 17:'M8 5V3h8v3h-3a8 8 0 1 1-4 1zM6 14h12M12 10v8',
 55:'M4 5l8-2 8 2-1 11-7 6-7-6zM7 8l5 4 5-4M12 12v6'
}
function glyph(x){
 const color=colors[x.color]||'#748f9c',shape=shapes[x.icon]||(page==='jewels'?shapes[20]:x.cat==='弹药'?'M9 4l3-3 3 3v15H9zM7 19h10v3H7zM9 8h6':x.cat==='素材'?shapes[46]:'M4 8l3-5h10l3 5-2 12H6zM4 8h16M9 8v4h6V8')
 return '<span class="ico"><svg width="25" height="25" viewBox="0 0 24 24" stroke="'+color+'" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.6" fill="'+color+'" fill-opacity=".28"><path d="'+shape+'"/></svg></span>'
}


function searchbar(ph='搜索物品或怪物'){
 return '<div class="search">'+icon('search')+'<input id="q" autocomplete="off" type="search" aria-label="'+ph+'" placeholder="'+ph+'" value="'+esc(search)+'"><kbd>Ctrl K</kbd></div>'
}
const unique=v=>[...new Set(v.filter(Boolean))]
const tidy=s=>String(s||'').normalize('NFKC').toLowerCase().replace(/[\s·的・【】]/gu,'')
function matches(x){
 const text=tidy(x.name+' '+(x.monster||'')+' '+(x.cat||''))
 return search.trim().split(/\s+/).every(part=>{
  let q=tidy(part);if(text.includes(q))return true
  let start=0
  for(let c of q){let i=text.indexOf(c,start);if(i<0)return false;start=i+1}
  return true
 })
}
function choices(list){
 const cats=unique(list.map(i=>i.cat)),mons=unique(list.map(i=>i.monster)).sort((a,b)=>a.localeCompare(b,'zh-CN'))
 if(!cats.includes(cat))cat=''
 if(!mons.includes(monster))monster=''
 return select('cat','全部类别',cats,cat)+(mons.length?select('monster','全部怪物',mons,monster):'')
}
function table(type,labels){
 return '<div class="list"><div id="thead" class="tablehead '+type+'">'+labels.map(x=>'<div>'+x+'</div>').join('')+'</div><div id="viewport" tabindex="0" aria-label="结果列表"><div id="space"></div><div id="rows"></div></div></div>'
}
function virtual(list,fn,height,scroll=0){
 const vp=$('#viewport'),target=$('#rows');if(!vp)return
 $('#space').style.height=list.length*height+'px';vp.scrollTop=scroll
 let from=-1,to=-1
 function paint(force=false){
  if(!vp.isConnected)return
  const a=Math.max(0,Math.floor(vp.scrollTop/height)-6),b=Math.min(list.length,Math.ceil((vp.scrollTop+vp.clientHeight)/height)+6)
  if(!force&&from===a&&to===b)return
  from=a;to=b
  const focus=document.activeElement,key=focus?.dataset?.qty
  target.style.transform='translateY('+(a*height)+'px)'
  target.innerHTML=list.length?list.slice(a,b).map((x,i)=>fn(x,a+i,height)).join(''):'<div class="empty">这里没有匹配的内容。试试其他关键词或筛选条件。</div>'
  if(key)target.querySelector('[data-qty="'+key+'"]')?.focus({preventScroll:true})
 }
 vlist={paint,list,vp,height};vp.onscroll=()=>paint()
 $('#thead').style.paddingRight=(vp.offsetWidth-vp.clientWidth+16)+'px'
 paint(true)
}
function line(type,inner,h,cls='',more=''){return '<div class="line '+type+' '+cls+'" style="height:'+h+'px" '+more+'>'+inner+'</div>'}
function invRows(){return page==='items'?items:db.jewels}
function owned(){return page==='items'?state.nums:state.jewels}
function before(){return page==='items'?state.original:state.oldJewels}
function rowItem(x,i,h){
 const n=owned()[x.id]||0,old=before()[x.id]||0,sel=selection.has(x.id),dirty=n!==old
 const check=x.write?'<input type="checkbox" aria-label="选择 '+esc(x.name)+'" data-check="'+x.id+'" '+(sel?'checked':'')+'>':'<span></span>'
 const title='<div class="thing" title="'+esc(x.note||x.name)+'">'+glyph(x)+'<div class="clip"><div class="strong clip">'+esc(x.name)+'</div>'+(dirty?'<small class="accent">原有 '+old+'　→　'+n+'</small>':'')+'</div></div>'
 const qty=x.write?'<div class="qty"><input type="number" min="1" max="'+(page==='items'?9999:999)+'" value="'+(n||'')+'" placeholder="0" data-qty="'+x.id+'" aria-label="'+esc(x.name)+'的数量">'+button('quick:'+x.id,'99','','quick '+(n?'ghost':'flat'),'title="直接设为 99"')+button('plus:'+x.id,'','plus','min ghost','aria-label="增加一个" title="加 1"')+'</div>':'<div class="right muted">'+(n||'不可入箱')+'</div>'
 return line('inv',check+title+'<span class="muted">'+x.cat+'</span><span class="clip">'+esc(x.monster||(x.common?'常用':'—'))+'</span><span class="ind">'+(x.rare?'RARE '+x.rare:'')+'</span>'+qty,h,(sel?'checked ':'')+(dirty?'changed':''),'data-row="'+x.id+'"')
}
function statSelection(){
 const n=filtered.filter(x=>x.write),m=n.filter(x=>selection.has(x.id)).length
 $('#all').checked=m>0&&m===n.length;$('#all').indeterminate=m>0&&m<n.length;$('#all').disabled=!n.length
 $('#sel').textContent=selection.size?'选中 '+selection.size+' 种':'按行勾选或全选'
 $('[data-act="apply"]').disabled=!selection.size
 $('[data-act="clear"]').hidden=!selection.size
 let found=monster||unique(n.map(x=>x.monster)).find(k=>tidy(k)===tidy(search))
 let target=$('[data-act="monster"]')
 if(target){target.hidden=!found;target.dataset.mon=found||'';target.textContent='补齐'+(found||'')+'素材'}
}
function filterInv(scroll=0){
 const nums=owned(),orig=before()
 filtered=invRows().filter(x=>(!cat||cat===x.cat)&&(!monster||x.monster===monster)&&matches(x)&&(
 ownership==='yes'?nums[x.id]>0:ownership==='no'?!nums[x.id]:ownership==='changed'?(orig[x.id]||0)!==(nums[x.id]||0):true))
 if(!search&&!monster&&!cat)filtered.sort((a,b)=>(!!nums[b.id])-(!!nums[a.id])||Number(b.write)-Number(a.write))
 $('#results').textContent=filtered.length+' 种';statSelection();virtual(filtered,rowItem,50,scroll)
}
function inventory(scroll){
 const normal=page==='items'
 $page.innerHTML='<div class="bar">'+searchbar(normal?'搜索素材、道具或怪物，例如「波衣龙」':'搜索装饰品，例如「攻击珠」')+'<span class="spacer"></span><span class="count">空位 '+(normal?state.free+' / '+state.cap:state.jf+' / '+state.jc)+'</span>'+(normal?button('common','补充常用品','fill','flat','title="按下方数量补足 20 种常用道具"'):'')+'</div>'+
 '<div class="filters">'+formTabs('ownership',[['','全部'],['yes','已拥有'],['no','未拥有'],['changed','已修改']],ownership)+(normal?choices(items):'')+button('reset','重置','','ghost')+'<div class="spacer"></div><span class="count" id="results"></span></div>'+
 table('inv',['<input type="checkbox" id="all" aria-label="选择所有筛选结果">',normal?'道具名称':'装饰品名称','类别',normal?'关联怪物':'','稀有度','<div class="right">持有数量　　</div>'])+
 '<div class="operations"><span id="sel" class="muted"></span>'+button('clear','清空','','ghost')+'<span class="spacer"></span>'+(normal?button('monster','补齐素材','','flat','hidden'):'')+'<select id="mode" aria-label="批量方式">'+[['fill','至少补至'],['set','统一设为'],['add','每种增加']].map(([k,t])=>option(k,t,mode)).join('')+'</select><input id="batch" aria-label="批量数量" type="number" min="1" max="'+(normal?9999:999)+'" value="'+esc(batch)+'">'+button('apply','批量应用','ok','primary')+'</div>'+
 '<div class="hint">'+(normal&&state.unmapped?'另有 '+state.unmapped+' 种未识别物品，原样保留。':'')+'数量框按回车或移开焦点确认。点「99」直接设为 99。'+(normal?'常用品和怪物补充按批量数量补足，已有更多时保留原数。':'仅调整箱内数量，已镶嵌的装饰品不变。')+'</div>'
 filterInv(scroll)
}
function qtyCheck(n){
 let max=page==='items'?9999:999
 if(!Number.isInteger(n)||n<1||n>max)throw Error('请输入 1 到 '+max+' 的整数。')
}
async function setQty(id,n){
 if(n===(owned()[id]||0))return
 qtyCheck(n);await change({op:page,ids:[id],mode:'set',count:n})
}
async function bulk(list,m,title){
 const n=Number($('#batch').value);qtyCheck(n);batch=n
 const ids=list.filter(x=>x.write&&(m==='fill'?(owned()[x.id]||0)<n:m==='set'?(owned()[x.id]||0)!==n:true)).map(x=>x.id)
 if(!ids.length)return notify('当前数量已满足条件')
 const added=ids.filter(id=>!Object.hasOwn(owned(),id)).length
 if(added>(page==='items'?state.free:state.jf))throw Error('需要 '+added+' 个空格，剩余容量不足。本批未写入。')
 if(m!=='fill'&&ids.length>1&&!await ask(title,'<p>将 '+ids.length+' 种物品'+(m==='set'?'设为':'各增加')+' '+n+' 个，使用 '+added+' 个新格子。</p>','确认修改'))return
 await change({op:page,ids,count:n,mode:m},title+' · 已修改 '+ids.length+' 种')
}
function draft(){
 const v={}
 if(page==='profile'&&hero())for(const x of state.profile){
  const i=$('#p'+x.field)
  if(i&&String(x.value)!==i.value)v[x.field]=i.value
 }
 return v
}
const hasDraft=()=>Object.keys(draft()).length>0
async function applyProfile(){
 const values=draft(),keys=Object.keys(values)
 if(!keys.length)return true
 if(keys.includes('Level')||keys.includes('HunterPoint')){
  if(!await ask('修改成长数据','<p>猎人点数受剧情上限影响，随从等级不会重算当前经验。请保留原始副本。</p>','继续'))return false
 }
 await change({op:'profiles',values})
 return true
}
async function leaveProfile(){
 if(!hasDraft())return true
 return ask('离开角色信息','<p>仍有未应用的表单修改。先取消并点击「应用修改」可保留这些内容。</p>','放弃未应用内容')
}
function profile(){
 const fields=state.profile
 const row=x=>'<div class="prop"><label for="p'+x.field+'">'+x.name+(x.field==='HunterPoint'?'<small>影响 HR 的累计点数，剧情上限仍生效</small>':x.field==='Level'?'<small>只改等级，当前经验保持不变</small>':'')+'</label>'+(x.max<0?'<span class="muted">'+esc(x.value)+'</span>':'<input id="p'+x.field+'" value="'+esc(x.value)+'" '+(x.max?'type="number" min="0" max="'+x.max+'"':'maxlength="16"')+'>')+'</div>'
 $page.innerHTML='<div class="stack"><div class="panel"><div class="cap pair">基本信息 <small>游玩 '+Math.floor(state.time/3600)+' 小时 '+Math.floor(state.time%3600/60)+' 分钟</small></div>'+fields.filter(x=>!x.max).map(row).join('')+'</div><div class="panel"><div class="cap">财富与成长</div>'+fields.filter(x=>x.max>0).map(row).join('')+'</div><div class="panel">'+fields.filter(x=>x.max<0).map(row).join('')+'</div><p class="hint">累计收入和当前余额分别存储。修改余额不会连带改动历史总额。名字最多 16 个 UTF-16 单元。</p></div><div class="pair"><span class="muted" id="pending">修改后点击应用，可整组撤销。</span>'+button('profiles','应用修改','ok','primary','disabled')+'</div>'
}
function history(){
 $page.innerHTML='<div class="stack"><div class="pair"><p>当前文件组 · '+state.cursor+' 步已应用</p>'+button('undo','撤销上一步','undo','',''+(state.cursor?'':'disabled'))+'</div><div class="panel">'+(state.history.length?[...state.history].reverse().map((x,i)=>'<details><summary class="'+(x.done?'':'muted')+'">'+(state.history.length-i)+'　'+esc(x.text)+(x.done?'':'　（已撤销）')+'</summary><p>'+esc(x.detail?.join('\n')||x.text)+'</p></details>').join(''):'<div class="empty">还没有修改。导出会得到与原件相同的副本。</div>')+'</div><p class="hint">最近 150 步可整批撤销或重做。关闭文件后清除记录。</p></div>'
}


function allGear(){
 if(page==='looks')return Object.entries(db.looks).filter(([k])=>Object.hasOwn(more.looks,k)).map(([key,x])=>({...x,key,unlocked:more.looks[key]}))
 if(page==='buddy')return [...more.owned.filter(x=>x.sex===21),...more.ot.map(x=>({...x,isOt:true}))]
 if(gearTab==='held')return more.owned.filter(x=>x.sex!==21)
 return Object.entries(db.gear).filter(([k])=>!k.startsWith('t:')).map(([key,x])=>({...x,key}))
}
function groupKey(k,sex){let [,a,b]=k.split(':');return k.startsWith('a:')?'a:'+sex+':'+b:'w:'+a}
function canAdd(x){return x.plain&&(more.templates[groupKey(x.key,0)]||more.templates[groupKey(x.key,1)])}
function gearLine(x,i,h){
 let action='',note=x.info||'',worn=x.worn?'<small class="accent">使用中</small>':''
 if(page==='looks')action=x.unlocked?'<span class="accent">已解锁</span>':button('look:'+i,'解锁','','flat')
 else if(page==='buddy')action=x.worn?'已穿戴':!x.isOt&&!more.owned.some(y=>y.sex===21&&y.worn)?'<span class="muted" title="请先在游戏内佩戴一枚护石再导入备份">无佩戴槽</span>':button('wear:'+i,'穿戴','','flat')
 else if(gearTab==='held')action=x.plain?button('swap:'+i,'换型号','','ghost'):'<span class="muted">'+(x.worn?'已穿戴':'只读')+'</span>'
 else action=canAdd(x)?button('gear:'+i,'添加','plus','flat'):x.plain?'<span class="muted" title="请先在游戏中保留一件同类、无强化、未镶珠的基础装备">缺同类模板</span>':'<span class="muted" title="特殊装备或缺少可核对的数据，不能直接添加">仅供查阅</span>'
 let name='<div class="thing"><span class="ico accent">'+icon(page==='looks'?'look':page==='buddy'?'paw':'gear',18)+'</span><div class="strong clip" title="'+esc(x.name)+'">'+esc(x.name)+(x.index!=null?'<small>第 '+(x.index+1)+' 格</small>':'')+'</div></div>'
 return line('equip',name+'<span>'+esc(x.cat)+'</span><span class="muted">'+esc(x.monster||'—')+'</span><span class="clip muted" title="'+esc(note)+'">'+esc(note||'—')+'</span><div class="right">'+action+'</div>',h)
}
function filterGear(scroll=0){
 filtered=allGear().filter(x=>(!cat||x.cat===cat)&&(!monster||x.monster===monster)&&matches(x)&&(!ownership||(page==='looks'?(ownership==='yes'?x.unlocked:!x.unlocked):canAdd(x))))
 $('#results').textContent=filtered.length+' 件';virtual(filtered,gearLine,55,scroll)
}
function gear(scroll){
 const all=allGear()
 const tabs=page==='gear'?formTabs('gt',[['held','装备箱'],['new','图鉴与添加']],gearTab):page==='looks'?formTabs('ownership',[['','全部'],['yes','已解锁'],['no','未解锁']],ownership):''
 const detail=page==='looks'?'只更改外观解锁标记，不向装备箱添加实体。请按拥有的游戏内容选择。':page==='buddy'?'可在已有物品间更换。护石按系列显示，多阶时显示最高阶名称。随从防具按系列与部位显示。':gearTab==='held'?'已穿戴、带珠、强化过和特殊装备只读。可替换同部位或同武器种类的普通型号。':'从当前角色未强化、未镶珠的同类普通装备创建新格，写入型号和生产标记。只开放能核实模板的型号。'
 const charms=page==='buddy'?'<div class="bar"><span class="hint">这里切换实际装备。坐骑、随从和猎人的造型可在外观工坊更换。</span><span class="spacer"></span>'+button('nav:studio','外观工坊','look','flat')+'</div>':'' 
 $page.innerHTML=charms+'<div class="bar">'+searchbar('搜索名称、种类或关联怪物')+'<span class="spacer"></span>'+tabs+'</div><div class="filters">'+choices(all)+(page==='gear'&&gearTab==='new'?formTabs('ownership',[['','全部'],['yes','可添加']],ownership):'')+button('reset','重置','','ghost')+'<span class="spacer"></span><span class="count" id="results"></span></div>'+table('equip',['名称','种类','关联怪物','属性 / 款式','<div class="right">操作</div>'])+'<div class="hint">'+detail+'</div>'
 filterGear(scroll)
}
async function equipChange(op,i){
 const x=filtered[i]
 if(op==='look'||op==='wear'){
  if(await ask(op==='look'?'解锁外观':'更换装备','<p>'+esc(x.cat+' · '+x.name+' '+(x.info||''))+'</p><p>修改后可在记录中撤销。实机效果尚未验证。</p>','确认'))await change({op,field:x.isOt?'ot':'hunter',key:x.key,index:x.index,count:1})
  return
 }
 const swap=op==='swap',armor=x.key.startsWith('a:')
 let html='<p>'+esc(x.name)+'　'+esc(x.info)+'</p>'
 if(swap){
  const alt=Object.entries(db.gear).filter(([k,m])=>m.plain&&k!==x.key&&groupKey(k,x.sex)===groupKey(x.key,x.sex))
  if(!alt.length)throw Error('没有确认过的同类别可替换型号。')
  html+='<select aria-label="目标型号" id="newGear">'+alt.map(([k,m])=>option(k,m.name+' · '+m.info)).join('')+'</select>'
 }else if(armor)html+='<select aria-label="款式" id="sex">'+[0,1].filter(j=>more.templates[groupKey(x.key,j)]).map(j=>option(j,j?'女款':'男款')).join('')+'</select>'
 html+='<p>'+ (swap?'只替换这格装备的型号。':'将使用一个空格，当前剩余 '+more.free+' 格。')+'同时开启对应的生产标记。不会更改剧情、强化等级或镶嵌内容。</p><div class="tip">模板已通过结构检查，游戏内效果仍需验证。请保留原始备份。</div>'
 if(await ask(swap?'更换普通型号':'添加到装备箱',html,swap?'替换':'添加'))await change({op,index:x.index,key:swap?$('#newGear').value:x.key,sex:swap?(x.sex===1?1:0):Number($('#sex')?.value||0)})
}
function filterTitles(scroll=0){
 filtered=Object.entries(db.titles).filter(([k,x])=>Object.hasOwn(more.titles,k)&&matches({...x,cat:x.info})&&(!ownership||(ownership==='yes')===more.titles[k])).map(([key,x])=>({...x,key}))
 $('#results').textContent=filtered.length+' 个'
 virtual(filtered,(x,i,h)=>line('titles','<span class="strong">'+esc(x.name)+'</span><span class="clip muted" title="'+esc(x.info)+'">'+esc(x.info||'—')+'</span><span class="right">'+(more.titles[x.key]?'<span class="accent">已解锁</span>':button('title:'+i,'解锁','','flat'))+'</span>',h),50,scroll)
}
function titles(scroll){
 if(!Object.keys(more.titles).length){
  $page.innerHTML='<p class="tip">该角色的称号结构或初始持有状态与核对样本不同，已经停止读写称号。</p>';return
 }
 $page.innerHTML='<div class="bar">'+searchbar('搜索称号或获得条件')+'<span class="spacer"></span>'+formTabs('ownership',[['','全部'],['yes','已解锁'],['no','未解锁']],ownership)+'<span class="count" id="results"></span></div>'+table('titles',['称号','获得条件','<div class="right">状态</div>'])+'<div class="hint">只修改猎人档案的称号标记。任务、奖杯与线上资料保持原状。效果尚未在 PS5 实机确认。</div>'
 filterTitles(scroll)
}
function filterRecords(scroll=0){
 filtered=more.records.filter(x=>matches(x)&&(!ownership||x.kill||x.capture))
 virtual(filtered,(x,i,h)=>line('record','<span class="strong">'+esc(x.name)+'</span>'+['kill','capture'].map(f=>'<span>'+button('record:'+i+':'+f,x[f]+'','',''+(x[f]?'flat':'ghost'),x[f]?'title="编辑"':'disabled')+'</span>').join(''),48),48,scroll)
}
function records(scroll){
 $page.innerHTML='<div class="bar">'+searchbar('搜索怪物')+formTabs('ownership',[['','全部'],['yes','已有记录']],ownership)+'</div>'+table('record',['大型怪物','讨伐','捕获'])+'<div class="hint">点击已有数字修改图鉴计数。未发生过的记录保持只读。任务履历、尺寸和奖章保持原样。</div>'
 filterRecords(scroll)
}
let treePage
async function tree(scroll,id){
 const r=await call('tree',{path:branch,offset,field:treeFilter})
 if(renderId!==id)return
 treePage=r
 const crumbs=['根目录',...r.trail].map((t,i)=>button('bread:'+i,esc(t),'',i===r.trail.length?'flat':'ghost')).join(icon('arrow',12))
 $page.innerHTML='<div class="tip">高级编辑会直接修改原始值。版本、身份、库存关键结构和未知字段已锁定。普通道具请在道具箱修改。</div><div class="bread">'+crumbs+'</div><div class="bar"><input type="search" id="treeFilter" placeholder="筛选当前层字段名" value="'+esc(treeFilter)+'">'+button('treeFilter','筛选','search')+'<span class="spacer"></span><small>'+Math.min(offset+1,r.total)+' – '+Math.min(offset+120,r.total)+' / '+r.total+'</small>'+button('prev','上一页','','',offset?'':'disabled')+button('next','下一页','','',offset+120<r.total?'':'disabled')+'</div>'+table('raw',['字段 / 下标','类型','值 / 子项数',''])
 virtual(r.rows,(x,i,h)=>line('raw','<span class="mono" title="'+esc(x.title)+'">'+esc(x.title)+'</span><span class="muted">'+x.type+'</span><span class="mono" title="'+esc(x.value)+'">'+esc(x.cls||'')+' '+esc(x.value)+'</span><div class="right">'+(x.child?button('child:'+i,'展开','arrow','ghost'):x.edit?button('raw:'+i,'编辑','','flat'):'<small>只读</small>')+'</div>',h,x.dirty?'changed':''),46,scroll)
 $('.bread').scrollLeft=100000
}
function help(){
 const content=[
 ['在 PS5 上使用','请先留一份未修改的 Garlic SaveMgr 解密备份。将 ZIP 拖入窗口，选择角色，搜索「波衣龙」，点击所需素材右侧的 99。导出后，ZIP 内的文件名和目录保持不变。若管理器要求导入文件夹，先将新 ZIP 解压到新目录，按原保存目录分别选择，保留 chives.json 和 sce_sys。只改角色时只需恢复对应角色目录。首次请只改一个已有素材并离线验证。'],
 ['BIN 与 Steam','单独导出的 BIN 会带有后缀，请在新建的备份副本中恢复为原文件名。PC 版需要原 SteamID64。应用不会切换平台或改绑账户。'],
 ['道具与批量操作','按名称或怪物搜索，支持跳字搜索。点行选择，表头全选全部筛选结果。补齐素材会处理该怪物所有已确认的专属素材。至少补至只增加不足的数量，统一设为会覆盖当前数量。常用品清单为 20 种。工具不删除库存格，不强行加入任务道具或鉴定品。'],
 ['键盘','Ctrl + O 打开　 Ctrl + K 或 / 搜索　 Ctrl + S 导出副本\\nCtrl + Z 撤销　 Ctrl + Y 重做　 Tab 切换　 Enter 确认。搜索后按 Enter 聚焦第一行数量。'],
 ['验证范围','仅接受已核对的 DSSS 版本 2 和存档结构。游戏内部版本号与补丁号不同。每次导出会重读并核验 ZIP 附件。结构验证不能验证游戏进度、线上数据或 PS5 回灌。仅使用自己的备份。'],
 ['外观工坊','选择鹭鹰龙、随从猫、猎人或同行角色。可按名称或获取条件搜索。换上只改当前造型。解锁会按游戏数据写入本地条件标记，部分奖励共用条件，确认框会列出关联款式。实机可能按进度重算，追加内容仍需游戏识别。配色可直接选择色块，支持双眼同步。'],
 ['关于','荒野工具箱 · Wilds Toolbox 1.1　非官方离线工具\\n基于 kvasszn / REE Save Editor，遵循 GPL v3。中文名称和游戏数据来自游戏资源。图标为类别示意。完整许可及来源见随附说明。']
 ]
 $page.innerHTML='<div class="stack">'+(state?'<div class="panel pad"><h2>'+esc(state.file)+'</h2><p>'+esc(state.platform)+'　DSSS 2 · 0x'+state.flags.toString(16).padStart(2,'0')+' · '+state.entries+' 个文件条目</p><small>结构版本 '+state.version+' / '+state.dataVersion+(state.game?'　公共档 GameVersion '+esc(state.game):'')+'</small></div>':'')+'<div class="panel">'+content.map(([t,p],i)=>'<details '+(i<3?'open':'')+'><summary>'+t+'</summary><p>'+esc(p).replaceAll('\\n','<br>')+'</p></details>').join('')+'</div>'+button('return',state?'返回编辑':'打开存档',state?'undo':'open','primary')+'</div>'
}
async function render(scroll=0){
 let id=++renderId;vlist=null;nav()
 if(page==='home')return landing()
 if(page==='help')return help()
 if(page==='history')return history()
 if(page==='profile')return profile()
 if(page==='tree')return tree(scroll,id)
 if(page==='studio')return openStudio(id,scroll)
 if(page==='items')items??=await data('items')
 else db??=await data('equipment')
 if(id!==renderId)return
 if(page==='items'||page==='jewels')return inventory(scroll)
 more??=await call('more')
 if(id!==renderId)return
 if(page==='records')records(scroll);else if(page==='titles')titles(scroll);else gear(scroll)
}
function refresh(){
 selection.clear()
 if(page==='items'||page==='jewels')filterInv()
 else if(page==='studio')filterStudio()
 else if(page==='records')filterRecords()
 else if(page==='titles')filterTitles()
 else filterGear()
}
function choose(id,val){
 if(!invRows().find(x=>x.id===id)?.write)return
 if(val)selection.add(id);else selection.delete(id)
 const row=$('[data-row="'+id+'"]')
 if(row){row.classList.toggle('checked',val);row.querySelector('[data-check]').checked=val}
 statSelection()
}


async function act(action){
 const [op,key,field]=action.split(':'),i=Number(key)
 if(['nav','undo','redo','close'].includes(op)&&!await leaveProfile())return
 if(op.startsWith('wc'))return studioAction(op,key,field)
 if(op==='profiles')return applyProfile()
 if(op==='nav')return key==='home'&&page==='home'?$('#file').click():go(key)
 if(op==='return')return state?go(hero()?'items':'tree'):$('#file').click()
 if(op==='theme'){theme=theme==='dark'?'light':'dark';localStorage.setItem('wildsTheme',theme);nav();return}
 if(op==='open')return $('#file').click()
 if(op==='close'){
  if(state.dirty&&!await ask('关闭存档','<p>确认已保留需要的导出副本。关闭后会清除当前编辑记录。</p>','关闭'))return
  await call('close');state=more=null;return go('home')
 }
 if(op==='undo'||op==='redo'){if(op==='undo'?!state.cursor:state.cursor===state.history.length)return;return change({op},op==='undo'?'已撤销':'已重做')}
 if(op==='save')return save()
 if(op==='savebin'){if(await ask('单独导出当前 BIN','<p>只导出 '+esc(active().file)+'。其他文件的改动不包含在内。</p>','导出 BIN'))await save(true);return}
 if(op==='reset'){cat=monster=search=ownership='';selection.clear();return render()}
 if(op==='ownership'){ownership=key;selection.clear();return render()}
 if(op==='gt'){gearTab=key;cat=monster=search=ownership='';return render()}
 if(op==='quick'||op==='plus')return setQty(i,op==='quick'?99:(owned()[i]||0)+1)
 if(op==='apply')return bulk(invRows().filter(x=>selection.has(x.id)),mode,'批量修改')
 if(op==='clear'){selection.clear();statSelection();vlist.paint(true);return}
 if(op==='common')return bulk(items.filter(x=>x.common),'fill','补充常用品')
 if(op==='monster'){let m=$('[data-act="monster"]').dataset.mon;return bulk(items.filter(x=>x.monster===m&&x.cat==='素材'),'fill','补齐'+m+'素材')}
 if(op==='profile'){
  let val=$(key==='Charm'?'#charm':'#p'+key).value
  if(key==='Level'||key==='HunterPoint'){
   if(!await ask('修改成长数据','<p>这会改变'+(key==='Level'?'随从等级，不会重算当前经验':'猎人点数。实际 HR 仍受剧情进度影响')+'。建议先保留副本。</p>','继续'))return
  }
  return change({op,field:key,value:val})
 }
 if(['look','wear','gear','swap'].includes(op))return equipChange(op,i)
 if(op==='title'){
  const x=filtered[i]
  if(await ask('解锁称号「'+x.name+'」','<p>'+esc(x.info)+'</p><p>只解锁本地档案中的这个称号。可在记录页撤销。</p>','解锁'))await change({op,index:Number(x.key),count:1})
  return
 }
 if(op==='record'){
  const x=filtered[i]
  if(await ask(x.name+' · '+(field==='kill'?'讨伐':'捕获')+'次数','<input id="num" type="number" required min="1" max="9999" value="'+x[field]+'">','应用'))await change({op,index:x.index,field,count:Number($('#num').value)})
  return
 }
 if(op==='raw'){
  const x=treePage.rows[i]
  if(await ask('编辑 '+x.title,'<p>'+esc(x.type)+' · 原值 '+esc(x.value)+'</p><input id="raw" value="'+esc(x.value)+'"><p>请自行确认此值与其他游戏数据的关系。</p>','写入副本'))await change({op,path:[...branch,x.index],value:$('#raw').value})
  return
 }
 if(op==='bread'||op==='child'||op==='treeFilter'){offset=0;treeFilter=op==='treeFilter'?$('#treeFilter').value:'';if(op==='bread')branch.length=i;if(op==='child')branch.push(treePage.rows[i].index);return render()}
 if(op==='prev'||op==='next'){offset+=op==='prev'?-120:120;return render()}
}
let lineUp=Promise.resolve()
function task(f){lineUp=lineUp.then(f).catch(async e=>{await problem(e);if(vlist)vlist.paint(true)})}
document.addEventListener('click',e=>{
 const hit=e.target.closest('[data-act]')
 if(hit){if(hit.dataset.act==='open'){$('#file').click();return}task(()=>act(hit.dataset.act));return}
 if(e.target.closest('input,select,button,dialog'))return
 const r=e.target.closest('[data-row]');if(r){const id=+r.dataset.row;choose(id,!selection.has(id))}
})
document.addEventListener('input',e=>{
 let x=e.target
 if(page==='profile'&&x.closest('.prop')){
  const n=Object.keys(draft()).length
  $('#pending').textContent=n?'有 '+n+' 项待应用':'修改后点击应用，可整组撤销。'
  $('[data-act="profiles"]').disabled=!n
 }
 if(x.id==='q'){search=x.value;refresh()}
 if(x.id==='batch'){batch=x.value}
})
document.addEventListener('change',e=>{
 let x=e.target,id=x.id,val=x.value
 if(id==='file'){const file=x.files[0];x.value='';task(()=>openFile(file))}
 if(id==='slot'){const dest=state.slots[Number(val)];task(async()=>{if(!await leaveProfile()){nav();return}state=await call('state',{doc:dest.doc,slot:dest.slot});more=null;await go(hero()?'items':'tree')})}
 if(id==='cat'){cat=val;refresh()}
 if(id==='monster'){monster=val;refresh()}
 if(id==='mode')mode=val
 if(id==='all'){
  selection.clear();if(x.checked)filtered.filter(t=>t.write).forEach(t=>selection.add(t.id))
  statSelection();vlist.paint(true)
 }
 if(x.dataset.check)choose(Number(x.dataset.check),x.checked)
 if(x.dataset.qty){
  const k=Number(x.dataset.qty),n=Number(val)
  if(!val){x.value=owned()[k]||'';return}
  task(()=>setQty(k,n))
 }
})
document.addEventListener('keydown',e=>{
 if($('#modal').open||waiting||e.isComposing)return
 let k=e.key.toLowerCase(),ctrl=e.ctrlKey||e.metaKey,editing=e.target.matches('input,select,textarea')
 if(ctrl&&k==='o'){e.preventDefault();$('#file').click();return}
 if(!state)return
 if(ctrl&&k==='s'){e.preventDefault();e.target.blur();task(()=>save());return}
 if(ctrl&&(k==='z'||k==='y')&&!editing){e.preventDefault();task(()=>act(k==='y'||e.shiftKey?'redo':'undo'));return}
 if((ctrl&&k==='k'||!editing&&k==='/')&&$('#q')){e.preventDefault();$('#q').focus();$('#q').select();return}
 if(k==='escape'&&editing){if(e.target.dataset.qty)e.target.value=owned()[e.target.dataset.qty]||'';e.target.blur();return}
 if(k==='enter'&&editing){
  const x=e.target
  if(x.id==='q'&&page==='studio'){e.preventDefault();$('#rows button:not(:disabled)')?.focus();return}
  if(x.id==='q'){$('[data-qty]')?.focus();$('[data-qty]')?.select()}
  if(x.dataset.qty)x.blur()
  if(x.id==='treeFilter')task(()=>act('treeFilter'))
  if(x.id==='batch'&&selection.size)task(()=>act('apply'))
  if(page==='profile'&&x.closest('.prop'))task(()=>applyProfile())
   else if(x.closest('.prop'))x.closest('.prop').querySelector('button')?.click()
 }
})
document.addEventListener('focusin',e=>{if(e.target.dataset.qty)e.target.select()})
window.addEventListener('resize',()=>vlist?.paint())
window.addEventListener('dragenter',e=>{if(e.dataTransfer.types.includes('Files')){drag++;$('#drag').hidden=false}})
window.addEventListener('dragleave',()=>{if(--drag<=0){drag=0;$('#drag').hidden=true}})
window.addEventListener('dragover',e=>e.preventDefault())
window.addEventListener('drop',e=>{e.preventDefault();drag=0;$('#drag').hidden=true;if($('#modal').open)return;let files=e.dataTransfer.files;if(files.length!==1)return notify('每次请打开一个 BIN 或 ZIP');let file=files[0];task(()=>openFile(file))})
window.addEventListener('beforeunload',e=>{if(state?.dirty||hasDraft()){e.preventDefault();e.returnValue=''}})
// An active connection keeps the local session alive even if browser timers are throttled.
const keepAlive=new EventSource('alive')
setInterval(()=>fetch('ping',{method:'POST',headers:{'X-Wilds':'1'}}).catch(()=>{}),28000)
task(async()=>{
 try{state=await call('state',{doc:-1})}catch(e){if(!e.message.includes('没有打开'))throw e}
 await go(!state?'home':hero()?'items':'tree')
})
