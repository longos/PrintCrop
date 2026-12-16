import {defineConfig} from 'vite'
import {svelte} from '@sveltejs/vite-plugin-svelte'

const dependencyInventory={
 name:'printcrop-dependency-inventory',
 generateBundle(_options,bundle){
  // Vite can inject module preload code in addition to the Rollup module graph.
  const packages=new Set(['vite'])
  for(const entry of Object.values(bundle)){
   if(entry.type!=='chunk')continue
   for(const [id,module] of Object.entries(entry.modules)){
    if(!module.renderedLength)continue
    const path=id.replaceAll('\\','/').split('/node_modules/')
    if(path.length===1)continue
    const parts=path.at(-1).split('/')
    packages.add(parts[0].startsWith('@')?parts.slice(0,2).join('/'):parts[0])
   }
  }
  this.emitFile({type:'asset',fileName:'bundled-packages.json',source:JSON.stringify([...packages].sort())+'\n'})
 }
}
export default defineConfig({plugins:[svelte(),dependencyInventory],build:{target:'safari16',rollupOptions:{external:['/wails/runtime.js']}}})
