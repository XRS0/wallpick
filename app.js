'use strict'
const $ = id => document.getElementById(id)
function node(tag, text, cls='') {
  const part = document.createElement(tag)
  part.className = cls
  if (text !== undefined) part.textContent = text
  return part
}
function row(title, value) {
  const line = node('div', undefined, 'row')
  line.append(node('h3', title), node('span', value, 'meta mono'))
  return line
}
function segment(id, labels, choose) {
  const buttons = labels.map((label, index) => {
    const b = node('button',label)
    b.onclick = () => { mark(index); choose(index) }
    $(id).append(b)
    return b
  })
  function mark(index) {
    buttons.forEach((b,i)=>b.setAttribute('aria-pressed', String(i===index)))
  }
  mark(0)
  return mark
}
function copyAction(button, read) {
  let timer
  const label = button.textContent
  button.onclick = async () => {
    const text = read()
    if (!text) return
    try {
      await navigator.clipboard.writeText(text)
      button.textContent = 'Copied'
    } catch {
      const field = node('textarea')
      field.value = text
      field.readOnly = true
      field.setAttribute('aria-label','Select and copy')
      button.closest('section').append(field)
      field.focus()
      field.select()
      field.onblur = () => field.remove()
      button.textContent = 'Select text'
    }
    clearTimeout(timer)
    timer = setTimeout(()=>button.textContent=label,1700)
  }
}
if(matchMedia('(hover:hover) and (prefers-reduced-motion:no-preference)').matches) {
  for (const el of document.querySelectorAll('.glass')) {
    el.addEventListener('pointermove', e => {
      const rect=el.getBoundingClientRect()
      el.style.setProperty('--x',e.clientX-rect.left+'px')
      el.style.setProperty('--y',e.clientY-rect.top+'px')
    })
  }
}

const presets=[
 ['Europe/Berlin','2026-10-25','02:30'],
 ['Europe/Berlin','2026-03-29','02:30'],
 ['Australia/Lord_Howe','2026-04-05','01:45'],
 ['Pacific/Apia','2011-12-30','12:00']
]
const inputs=['zone','date','time'].map($)
const zones=new Set(['UTC','America/New_York','Asia/Tokyo',...presets.map(p=>p[0]),...(Intl.supportedValuesOf?.('timeZone')||[])])
for(const value of [...zones].sort()){
  const opt=node('option')
  opt.value=value
  $('zones').append(opt)
}
const selectCase=segment('cases',['Repeat','Gap','30 min','Lost day'],start)
const picker=node('div')
picker.id='day-picker'
$('output').after(picker)
function start(i){
  selectCase(i)
  inputs.forEach((el,k)=>el.value=presets[i][k])
  update()
}
for(const input of inputs)input.oninput=()=>{selectCase(-1);update()}
function update(){
  picker.replaceChildren()
  const day=$('date').value
  const data=call($('zone').value.trim(),day+'T'+$('time').value)
  if(data.error)return
  const count=data.choices.length
  $('caption').textContent=count>1?'The clock repeats. Both instants are valid.':count===1?'This clock reading occurs exactly once.':'The clock skips this reading. There is no matching instant.'
  if(!count)$('output').append(node('div','No UTC candidates','data mono'))
  data.choices.forEach((choice,i)=>{
    const line=node('div',undefined,'entry')
    line.append(row(count===1?'Only occurrence':i===0?'Earlier':'Later',choice.zone+' · UTC'+choice.offset),node('pre',choice.utc.replace('T',' ').replace('Z',' UTC')))
    $('output').append(line)
  })
  setExport(JSON.stringify(data.choices,null,2))
  const days=node('div',undefined,'days')
  picker.append(node('h3','Occurrences by date'),days)
  for(const d of data.days){
    const button=node('button')
    button.setAttribute('aria-pressed',String(d.date===day))
    button.setAttribute('aria-label',d.date+' · '+d.count+(d.count===1?' occurrence':' occurrences'))
    button.append(node('span',new Date(d.date+'T12:00:00Z').toLocaleDateString('en-GB',{timeZone:'UTC',day:'numeric',month:'short'})),node('strong',d.count))
    button.onclick=()=>{
      selectCase(-1)
      $('date').value=d.date
      update()
      picker.querySelector('[aria-pressed=true]')?.focus({preventScroll:true})
    }
    days.append(button)
  }
}

let engine, exportText = ''
copyAction($('copy'), () => exportText)
function showError(message) {
  $('problem').hidden = !message
  $('problem').textContent = message || ''
}
function call(...args) {
  const data = JSON.parse(window.runExample(...args))
  showError(data.error)
  $('output').replaceChildren()
  $('caption').textContent = ''
  setExport('')
  return data
}
function setExport(text) {
  exportText = text
  $('copy').disabled = !text
}
async function boot() {
  $('controls').inert = true
  $('reset').disabled = true
  $('copy').disabled = true
  try {
    engine = new Go()
    const result = await fetch('engine.wasm')
    if (!result.ok) throw new Error('Failed to fetch the Go module')
    const module = await WebAssembly.instantiate(await result.arrayBuffer(), engine.importObject)
    engine.run(module.instance).catch(() => showError('The Go runtime stopped. Reload this page to start over.'))
    if (!window.runExample) throw new Error('Go is unavailable')
    $('controls').inert = false
    $('reset').disabled = false
    $('reset').onclick = () => start(0)
    start(0)
  } catch {
    $('caption').textContent = ''
    showError('Unable to start Go. Open this page over HTTP in a browser with WebAssembly enabled, then reload.')
  }
}
boot()
