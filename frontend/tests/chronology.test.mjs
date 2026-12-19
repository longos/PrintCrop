import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {test} from 'node:test'
import {runInNewContext} from 'node:vm'

test('standalone chronology sorts date and hour in either direction',()=>{
 const template=readFileSync(new URL('../../internal/app/chronology.html',import.meta.url),'utf8')
 const script=template.match(/<script>([\s\S]+)<\/script>/)[1]
 const rows=[
  ['late','2024-02-02','22:00:00'],
  ['missing','',''],
  ['other day','2024-02-01','20:00:00'],
  ['early','2024-02-02','06:00:00'],
  ['same time','2024-02-02','06:00:00'],
 ].map(([name,date,time])=>({name,dataset:{date,time}}))
 const buttons=['date','time'].map(key=>{
  const arrow={}
  return {dataset:{key},parentElement:{setAttribute(_,sort){this.sort=sort}},
   querySelector:()=>arrow,addEventListener(_,click){this.click=click}}
 })
 const body={rows,append(fragment){this.rows=fragment.rows}}
 const document={querySelector:()=>body, querySelectorAll:()=>buttons,
  createDocumentFragment:()=>({rows:[],append(row){this.rows.push(row)}})}
 const order=()=>body.rows.map(row=>row.name)
 runInNewContext(script,{document})
 assert.deepEqual(order(),['other day','early','same time','late','missing'])
 buttons[0].click()
 assert.deepEqual(order(),['late','early','same time','other day','missing'])
 assert.equal(buttons[0].parentElement.sort,'descending')
 buttons[1].click()
 assert.deepEqual(order(),['early','same time','other day','late','missing'])
 buttons[1].click()
 assert.deepEqual(order(),['late','other day','early','same time','missing'])
 assert.equal(buttons[0].parentElement.sort,'none')
 assert.equal(buttons[1].parentElement.sort,'descending')
})
