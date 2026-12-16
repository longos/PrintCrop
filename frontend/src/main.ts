import {mount,tick} from 'svelte'
import App from './App.svelte'
import {call} from './model'
import './style.css'

const runtime='/wails/runtime.js'
import(/* @vite-ignore */runtime).then(async()=>{
 const target=document.getElementById('app')!
 mount(App,{target})
 if(new URLSearchParams(location.search).get('printcrop-smoke')==='1'){
  await tick()
  if(!target.querySelector('header button'))throw new Error('PrintCrop controls did not mount')
  await call('SmokeReady')
 }
}).catch(e=>{document.body.textContent=String(e)})
