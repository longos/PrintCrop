import test from 'node:test'
import assert from 'node:assert/strict'
import {center,drag,rotate,eligible,shortcut,message,needsAdjustment} from '../src/model.ts'
const photo={W:600,H:400,CW:300,CH:200,X:150,Y:100,Scale:.5,Status:'new'}
test('normalized gestures and rotation',()=>{
 assert.deepEqual(center(photo),[.5,.5])
 assert.deepEqual(drag(photo,.25,-.25,false),[.75,.25,.5])
 assert.deepEqual(drag(photo,.25,.25,true),[.5,.5,1])
 assert.equal(rotate(photo),'portrait')
 assert.equal(rotate({...photo,CW:100}),'landscape')
})
test('bulk approval leaves skipped, failed and inexact frames alone',()=>{
 assert.ok(eligible(photo))
 for(const fields of [{Status:'skipped'},{Error:'bad'},{Deviation:2}])assert.ok(!eligible({...photo,...fields}))
})
test('keyboard protects fields',()=>{
 assert.equal(shortcut('O',true,'BODY'),'open')
 assert.equal(shortcut('R',false,'BODY'),'r')
 for(const tag of ['INPUT','TEXTAREA','SELECT'])assert.equal(shortcut(' ',false,tag),'')
 assert.equal(shortcut('d',false,'DIV',true),'')
})

test('distinguishes import errors from export limitations',()=>{
 assert.match(message('invalid or unsupported JPEG'),/EXIF/)
 assert.match(message(new Error('unsupported multi-picture JPEG')),/MPF/)
 assert.match(message('invalid MPF image index'),/przesunięcia/)
 assert.match(message('crop cannot be mapped losslessly to the HDR gain map'),/siatki mapy HDR/)
 assert.equal(message('other'),'other')
 assert.match(message('Sprawdź podgląd po wyłączeniu opcji.\ncrop cannot be mapped losslessly to the HDR gain map'),/wyłączeniu opcji.*siatki mapy HDR/)
 assert.doesNotMatch(message('crop cannot be mapped losslessly to the HDR gain map'),/Usuń dane prywatne/)
})

test('private mode flags only crops requiring adjustment',()=>{
 const tilted={...photo,NeedsFit:true}
 assert.equal(needsAdjustment(tilted,false),false)
 assert.equal(needsAdjustment(tilted,true),true)
 assert.equal(needsAdjustment({...tilted,NeedsFit:false},true),false)
})
