import {mount} from 'svelte'
import App from './App.svelte'
import './style.css'

const runtime='/wails/runtime.js'
import(/* @vite-ignore */runtime).then(()=>mount(App,{target:document.getElementById('app')!})).catch(e=>{document.body.textContent=String(e)})
