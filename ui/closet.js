// SPDX-License-Identifier: GPL-3.0
'use strict'
const actors={Seikret:'鹭鹰龙',Palico:'随从猫',Hunter:'猎人',NPC:'同行角色'}
const sections={
 Seikret:[['ride','骑装'],['pendant','挂饰'],['color','配色']],
 Palico:[['catHead','头部外观'],['catBody','身体外观'],['catHand','武器外观'],['palico','毛发与彩绘'],['color','配色']],
 Hunter:[['main','主武器挂饰'],['sub','副武器挂饰'],['hunter','发型与彩绘'],['color','配色']],
 NPC:[['alma','阿尔玛服装'],['glasses','阿尔玛眼镜'],['erik','艾瑞克服装'],['gemma','杰玛服装']]
}
const makeup={
 palico:{pFur:'毛色花纹',pTail:'尾巴',pEar:'耳毛',pFace:'面部毛发',pLong:'长毛',pPaint1:'彩绘一',pPaint2:'彩绘二'},
 hunter:{hair:'发型',brow:'眉形',beard:'络腮胡',moustache:'唇须',paint1:'彩绘一',paint2:'彩绘二',paint3:'彩绘三'}
}
const labelFor={ride:'骑装',pendant:'挂饰',catHand:'随从武器外观',alma:'阿尔玛服装',glasses:'阿尔玛眼镜',erik:'艾瑞克服装',gemma:'杰玛服装'}
const asList=k=>({main:'pendant',sub:'pendant',pPaint1:'pPaint',pPaint2:'pPaint',paint1:'paint',paint2:'paint',paint3:'paint'})[k]||k
let wardrobeData,dyeData,wearState,who='Seikret',part='ride',refNames=[],refIndex=0
function resetStudio(){who='Seikret';part='ride';refNames=[];refIndex=0}
const selectedNPC=()=>part==='glasses'?'alma':part
function currentStyle(key=part){return wardrobeData[asList(key)].find(t=>t.id===wearState.current[key])}
function gateOf(x){return part==='catHand'?wearState.cats[x.id]:x.gate?wearState.flags[x.gate]:undefined}
const statusText=x=>gateOf(x)===true?'已开启':gateOf(x)===false?'可解锁':x.gate?'版本不符':x.dlc?'追加内容':x.owned?'独立持有记录':'仅换装'
function sourceText(x){
 const tags=[x.source,x.dlc?'需对应追加内容':'',x.owned&&!x.dlc?'持有标记未核实':''].filter(Boolean)
 if(tags.length)return tags.join(' · ')
 if(part==='catHand'&&x.id>0)return '随从外观记录'
 if(part==='catHead'||part==='catBody')return '保留实际装备'
 return '当前穿戴'
}
async function openStudio(renderToken,scroll){
 const [w,styles]=await Promise.all([call('wardrobe'),wardrobeData||data('wardrobe')])
 if(renderToken!==renderId)return
 wearState=w;wardrobeData=styles
 const top='<div class="bar wcTop">'+formTabs('wcWho',Object.entries(actors),who)+'<span class="spacer"></span><span class="count">外观工坊</span></div><div class="filters wcParts">'+sections[who].map(([k,t])=>button('wcPart:'+k,t,'',k===part?'flat':'ghost','aria-pressed="'+(k===part)+'"')).join('')+'</div>'
 if(part==='color'){
  if(who==='Seikret')dyeData??=await data('dyes')
  if(renderToken!==renderId)return
  return renderColors(top)
 }
 if(makeup[part])return renderMakeup(top)
 const set=wardrobeData[asList(part)]
 const hasGates=set.some(x=>typeof gateOf(x)==='boolean')
 if(!hasGates)ownership=''
 const active=currentStyle()
 const heroLine=who==='NPC'?referenceBar():'<div class="wcCurrent"><span>当前</span><strong class="clip">'+esc(active?.name||'此存档的穿戴位置未通过核对')+'</strong><span class="spacer"></span><span id="wcCount"></span></div>'
 const tools='<div class="bar wcSearch">'+searchbar(part==='ride'?'搜索骑装或任务，例如「风鸣」':'搜索款式或获取条件')+'<span class="spacer"></span>'+(hasGates?formTabs('ownership',[['','全部'],['off','可解锁'],['on','已开启']],ownership)+button('wcUnlockAll','解锁筛选项','','flat','id="wcBatch"'):'<span class="count">'+set.length+' 款</span>')+'</div>'
 const hint=who==='NPC'?'解锁只改本地条件。换装需核对实际穿戴，也可以从参考存档复制该人物的造型。':part==='catHand'?'解锁只改随从武器外观记录。换上不改变实际装备与数值。':part==='catHead'||part==='catBody'?'这里仅更换当前外观。防具的永久解锁位置未核实，个别款式可能需要成套搭配。':'解锁写入本地条件，游戏可能按进度重算。换上只改当前造型，无法授予追加内容。'
 $page.innerHTML=top+heroLine+tools+table('outfit',['款式','获取或适用条件','本地标记','<div class="right">操作</div>'])+'<div class="hint">'+hint+'</div>'
 filterStudio(scroll)
}
function filterStudio(scroll=0){
 const src=wardrobeData[asList(part)]
 if(!src||!$('#viewport'))return
 filtered=src.filter(x=>matches({...x,cat:sourceText(x)})&&(!ownership||gateOf(x)===(ownership==='on')))
 const pending=filtered.filter(x=>gateOf(x)===false)
 if($('#wcBatch')){
  $('#wcBatch').disabled=pending.length===0
  $('#wcBatch').textContent='解锁筛选项 · '+pending.length
 }
 if($('#wcCount'))$('#wcCount').textContent=filtered.length+' / '+src.length+' 款'
 virtual(filtered,(x,i,h)=>{
  const equipped=wearState.current[part]===x.id
  const unlocked=gateOf(x)
  const status=unlocked===false?button('wcUnlock:'+x.id,'解锁','','flat','aria-label="解锁'+esc(x.name)+'"'):'<span class="'+(unlocked?'accent':'muted')+'">'+statusText(x)+'</span>'
  const available=who==='NPC'?!!wearState.npc[selectedNPC()]:!!currentStyle()
  const changeBtn=equipped?'<span class="accent flex right">'+icon('ok',15)+'当前</span>':available?button('wcWear:'+x.id,who==='NPC'?'换装':'换上','','','aria-label="换上'+esc(x.name)+'"'):'<span class="muted">未识别</span>'
  const sym=who==='NPC'?'hunter':who==='Palico'?'paw':part==='ride'?'feather':'jewel'
  return line('outfit','<div class="thing"><span class="ico '+(equipped?'accent':'muted')+'">'+icon(sym,19)+'</span><span class="clip strong" title="'+esc(x.name)+'">'+esc(x.name)+'</span></div><div class="wcSource" title="'+esc(sourceText(x))+'">'+esc(sourceText(x))+'</div><div>'+status+'</div><div class="right">'+changeBtn+'</div>',h,equipped?'wcWorn':'')
 },52,scroll)
}
async function unlockStyles(rows){
 if(!rows.length)return
 const flags=new Set(rows.map(x=>x.gate).filter(Boolean))
 const linked=part==='catHand'?rows.map(t=>t.name):Object.entries(labelFor).flatMap(([k,t])=>wardrobeData[k].filter(x=>flags.has(x.gate)).map(x=>t+' · '+x.name))
 const story=part!=='catHand'
 const msg=story?'会开启 '+flags.size+' 组任务或对话条件。多款奖励可能共用同一个条件，下方列出已核实的关联外观。':'会开启对应的随从武器外观记录，保留原有穿戴。'
 const notice=story?'这些标记可能影响其他共用条件的内容。不会替你完成任务、改对话进度或授予追加内容。游戏可能重算条件，尚未实机验证。':'仅修改所列外观的标记，不添加实际装备。尚未实机验证。'
 if(await ask('解锁 '+linked.length+' 款关联外观','<p>'+msg+'</p><div class="wcLinks">'+linked.map(t=>'<div>'+esc(t)+'</div>').join('')+'</div><div class="tip">'+notice+'</div>','开启标记')){
  await change({op:'dress',mode:'unlock',field:part,ids:rows.map(t=>t.id)},'已开启本地标记，关联 '+linked.length+' 款，可撤销')
 }
}
async function wearStyle(key,x){
 if(who==='NPC')return npcWear(x)
 const old=currentStyle(key)
 if(!old||!x||old.id===x.id)return
 if(x.dlc||x.owned||x.gate&&wearState.flags[x.gate]!==true||key==='catHand'&&x.id>0&&!wearState.cats[x.id]){
  const risk=x.dlc?'该款关联追加内容，需要游戏本身识别相应内容。':'这项操作不更改持有或解锁条件。'
  if(!await ask('换上「'+x.name+'」','<p>'+risk+' 如果条件未满足，游戏可能恢复原装扮或不显示。</p><p>当前为「'+esc(old.name)+'」。修改只在导出副本里生效。</p>','仅换上'))return
 }
 await change({op:'dress',mode:'wear',field:key,index:x.id})
}
function renderMakeup(top){
 const controls=Object.entries(makeup[part]).map(([k,t])=>{
  const value=currentStyle(k)
  const choices=wardrobeData[asList(k)].map(x=>option(x.id,x.name+(x.dlc?' · 追加内容':''),value?.id)).join('')
  return '<div class="prop"><label for="style-'+k+'">'+t+'</label>'+(value?'<select id="style-'+k+'" data-style="'+k+'">'+choices+'</select>':'<small>未识别该区域，保留原值</small>')+'</div>'
 }).join('')
 $page.innerHTML=top+'<div class="stack"><div class="panel">'+controls+'</div><div class="hint">选择后立即记入修改记录，可逐项撤销。样式序号按游戏缩略图清单排列。彩绘强度、位置和颜色保留原值，强度为零时可能看不见。</div></div>'
}
function referenceBar(){
 const have=refNames.length!==0
 const pick=have?'<select id="wcRef" aria-label="选择参考角色">'+refNames.map((n,i)=>option(i,n,refIndex)).join('')+'</select>':'<span class="small">从另一份 ZIP 或 BIN 读取造型</span>'
 return '<div class="bar wcRefs">'+button('wcReference',have?'更换参考存档':'读取参考存档','open','ghost')+pick+'<span class="spacer"></span>'+(have?button('wcCopy','复制整套造型','','flat'):'')+'</div>'
}
async function readWardrobeFile(file){
 if(!file||!state||page!=='studio'||who!=='NPC')return
 let steam=''
 for(;;){
  try{
   refNames=await wait('只读解析参考存档…',()=>call('reference?name='+encodeURIComponent(file.name),file,{'X-Steam':steam,'X-Revision':String(state.rev)}))
   refIndex=0;await render();return
  }catch(err){
   if(!err.message.includes('SteamID64')&&err.message!=='PCID')throw err
   if(!await ask('读取 Steam 参考存档','<p>输入参考存档所属的 SteamID64。</p><input id="refsteam" required pattern="[0-9]{1,20}">'))return
   steam=$('#refsteam').value
  }
 }
}
async function npcWear(x){
 const single=part!=='glasses'&&wearState.npc[part]?.canIdentify
 const pair=refNames.length>0
 if(!pair&&!single){
  if(await ask('用另一份存档核对穿戴','<p>当前存档无法单独确定这项穿戴的位置。请选一份该人物仅更换过这项造型的游戏备份，用两份已知穿戴核对。也可以直接复制参考存档中此人的完整造型。</p><p>阿尔玛眼镜对照需在两份存档里都已开启游戏内「更换眼镜」。</p>','选择参考存档'))$('#reference').click()
  return
 }
 const which=(id,t)=>'<label for="'+id+'">'+t+'</label><select id="'+id+'" required>'+option('','请选择游戏里实际显示的款式')+wardrobeData[part].filter(y=>pair||y.id!==0).map(y=>option(y.id,y.name)).join('')+'</select>'
 const body='<p>'+esc(labelFor[part])+' · '+esc(x.name)+'。请按游戏里看到的实际穿戴核对。无法唯一对应时会停止写入。</p>'+which('npcA','当前存档中穿戴的款式')+(pair?which('npcB','参考存档中穿戴的款式'):'')+'<div class="hint">仅换当前造型。'+(x.dlc?'需要游戏识别相应追加内容。':'')+'不会更改解锁标记。</div>'
 if(await ask('核对后换装',body,'核对并换上')){
  const ids=[Number($('#npcA').value)]
  if(pair)ids.push(Number($('#npcB').value))
  await change({op:'npc',mode:pair?'pair':'single',field:part,index:x.id,offset:refIndex,ids})
 }
}
async function studioAction(op,key){
 if(op==='wcWho'||op==='wcPart'){
  if(op==='wcWho'){who=key;part=sections[who][0][0]}else part=key
  search=ownership='';return render()
 }
 if(op==='wcReference')return $('#reference').click()
 if(op==='wcCopy'){
  const k=selectedNPC()
  if(await ask('复制'+labelFor[k]+(k==='alma'?'和眼镜':''),'<p>来源为 '+esc(refNames[refIndex])+'。只替换这个人的整组换装参数，不改其他人物、剧情或追加内容。导出前可以撤销。</p>','复制这套'))await change({op:'npc',mode:'copy',field:k,offset:refIndex})
  return
 }
 if(op==='wcTint')return editDye(key)
 if(op==='wcPalette')return usePalette()
 const rows=wardrobeData[asList(part)]
 if(op==='wcWear')return wearStyle(part,rows.find(x=>x.id===Number(key)))
 if(op==='wcUnlock')return unlockStyles(rows.filter(x=>x.id===Number(key)&&gateOf(x)===false))
 if(op==='wcUnlockAll')return unlockStyles(filtered.filter(x=>gateOf(x)===false))
}
document.addEventListener('change',e=>{
 const el=e.target
 if(el.id==='reference'){const f=el.files[0];el.value='';task(()=>readWardrobeFile(f))}
 if(el.id==='wcRef')refIndex=Number(el.value)
 if(el.dataset.style){
  const k=el.dataset.style,choice=wardrobeData[asList(k)].find(x=>x.id===Number(el.value))
  el.value=currentStyle(k).id
  task(()=>wearStyle(k,choice))
 }
})



// Swatches show an sRGB approximation of the saved HSV controls, not an in-engine render.
function swatch([h,s,v]){
 h=h/60;s/=100;v/=100
 const component=n=>{const k=(n+h)%6;return Math.round(255*(v-v*s*Math.max(0,Math.min(k,4-k,1)))).toString(16).padStart(2,'0')}
 return '#'+[5,3,1].map(component).join('')
}
function hsv(hex){
 const [r,g,b]=[1,3,5].map(i=>parseInt(hex.slice(i,i+2),16)/255)
 const v=Math.max(r,g,b),d=v-Math.min(r,g,b)
 const h=d===0?0:v===r?(g-b)/d:v===g?2+(b-r)/d:4+(r-g)/d
 return [Math.round((h*60+360)%360),v?Math.round(100*d/v):0,Math.round(v*100)]
}
const colorDot=v=>'<span class="wcDot" style="background:'+swatch(v)+'"></span>'
const dyesFor=()=>wearState.colors?.filter(t=>t.actor===who)||[]
function renderColors(top){
 const rows=dyesFor().map(t=>'<div class="wcDye">'+colorDot(t.values)+'<span class="strong">'+esc(t.title)+'</span><small>'+t.values.map(v=>+v.toFixed(2)).join('　')+'</small>'+button('wcTint:'+t.key,'调色','','flat')+'</div>').join('')
 const preset=who==='Seikret'&&dyesFor().length===6?'<div class="bar wcRefs"><label for="wcPalette">游戏配色</label><select id="wcPalette">'+wardrobeData.ride.filter(x=>dyeData[x.id]).map(x=>option(x.id,x.name)).join('')+'</select><span id="preview" class="flex"></span><span class="spacer"></span>'+button('wcPalette','套用配色','','flat')+'</div>':''
 $page.innerHTML=top+'<div class="stack">'+preset+(rows?'<div class="panel">'+rows+'</div>':'<div class="empty">此版本的配色结构尚未确认，已保留原值。</div>')+'<div class="hint">数字依次为色相、饱和度、明度。色块用于预览，实际效果受材质和场景光源影响。修改颜色不会改变透明度与花纹范围。</div></div>'
 const ctrl=$('#wcPalette')
 if(ctrl){ctrl.onchange=()=>$('#preview').innerHTML=Object.values(dyeData[ctrl.value]).map(colorDot).join('');ctrl.onchange()}
}
async function usePalette(){
 const el=$('#wcPalette'),palette=dyeData[el.value]
 const values=Object.fromEntries(dyesFor().filter(x=>palette[x.key]&&x.values.join()!==palette[x.key].join()).map(x=>[x.key,palette[x.key].join()]))
 if(!Object.keys(values).length)return notify('已是这套配色')
 if(await ask('套用「'+el.selectedOptions[0].text+'」配色','<p>将同时调整身体、羽毛、花纹和眼睛的颜色，保留当前骑装和挂饰。</p><div class="flex">'+Object.values(palette).map(colorDot).join('')+'</div>','套用配色'))await change({op:'dye',values})
}
async function editDye(key){
 const t=dyesFor().find(x=>x.key===key)
 const eye=key.endsWith('Left')||key.endsWith('Right')
 const other=key[0]+(key.endsWith('Left')?'Right':'Left')
 const sliders=t.values.map((v,i)=>'<label class="wcChannel"><span>'+['色相','饱和度','明度'][i]+'</span><input id="sld'+i+'" type="range" min="0" max="'+(i?100:360)+'" step="any" value="'+v+'"><input id="num'+i+'" aria-label="'+['色相','饱和度','明度'][i]+'数值" type="number" min="0" max="'+(i?100:360)+'" step="any" required value="'+v+'"></label>').join('')
 const body='<div class="wcCompare">'+colorDot(t.values)+icon('arrow')+'<input aria-label="颜色选择器" type="color" id="pick" value="'+swatch(t.values)+'"><small>点击色块选色，也可以拖动滑块</small></div>'+sliders+(eye&&dyesFor().some(x=>x.key===other)?'<label class="flex wcSync"><input type="checkbox" id="both">将另一只眼睛同步为此颜色</label>':'')
 const ok=ask(actors[who]+' · '+t.title,body,'应用颜色')
 const pick=$('#pick'),num=[0,1,2].map(i=>$('#num'+i)),sld=[0,1,2].map(i=>$('#sld'+i))
 const values=()=>num.map(x=>Number(x.value))
 pick.oninput=()=>hsv(pick.value).forEach((x,i)=>num[i].value=sld[i].value=x)
 num.forEach((n,i)=>{
  n.oninput=()=>{if(n.validity.valid){sld[i].value=n.value;pick.value=swatch(values())}}
  sld[i].oninput=()=>{n.value=Math.round(sld[i].value);pick.value=swatch(values())}
 })
 if(await ok){
  const vals={[key]:values().join()}
  if($('#both')?.checked)vals[other]=vals[key]
  if(!dyesFor().some(x=>Object.hasOwn(vals,x.key)&&x.values.join()!==vals[x.key]))return
  await change({op:'dye',values:vals})
 }
}
