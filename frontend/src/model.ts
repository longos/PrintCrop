export type Photo={
 ID:number; Name:string; Format:string; Orientation:string; Status:string; Error:string
 W:number; H:number; X:number; Y:number; CW:number; CH:number
 NeedsFit:boolean; FitScale:number; FitW:number; FitH:number; Scale:number; StepX:number; StepY:number; Deviation:number
}
export type ChronologyResult={Name:string; Error:string; Included:number; NoEXIF:number; Unreadable:number}
export type Progress={
 Stripped:boolean; Running:boolean; Cancelled:boolean; Total:number; Done:number; Skipped:number
 JPEG:boolean; WritingHTML:boolean; HTML:ChronologyResult|null; Results:{ID:number;Name:string;Error:string}[]
}
export type Mode='grid'|'detail'|'proof'
function runtime(){
 return (window as unknown as {wails:{
  Call:{ByName:(name:string,...args:unknown[])=>Promise<unknown>}
  Events:{On:(name:string,fn:()=>void)=>()=>void}
 }}).wails
}
export function call<T>(method:string,...args:unknown[]):Promise<T>{
 return runtime().Call.ByName('main.Desktop.'+method,...args) as Promise<T>
}
export function onChronology(fn:()=>void){return runtime().Events.On('printcrop:chronology',fn)}
export const center=(p:Photo,dx=0,dy=0)=>[(p.X+p.CW/2)/p.W+dx,(p.Y+p.CH/2)/p.H+dy]
export function drag(p:Photo,dx:number,dy:number,resize:boolean){
 const [x,y]=center(p)
 return resize ? [x,y,p.Scale*(1+dx*p.W/p.CW+dy*p.H/p.CH)] : [x+dx,y+dy,p.Scale]
}
export function rotate(p:Photo){
 return p.CW>p.CH?'portrait':p.CW<p.CH?'landscape':p.Orientation==='portrait'?'landscape':'portrait'
}
export function eligible(p:Photo){return !p.Error && !p.Deviation && p.Status==='new'}
export function shortcut(key:string,meta:boolean,tag:string,editable=false){
 if(editable || ['INPUT','TEXTAREA','SELECT'].includes(tag))return ''
 return meta?(key.toLowerCase()==='o'?'open':''):key.toLowerCase()
}
const jpegErrors:Record<string,string>={
 'invalid or unsupported JPEG':'Nie można odczytać struktury JPEG lub metadanych EXIF.',
 'unsupported data after JPEG end marker':'Plik zawiera dodatkowe dane po obrazie JPEG. Eksport mógłby je utracić.',
 'unsupported Motion Photo trailer':'To zdjęcie Motion Photo ma dołączony film. PrintCrop wstrzymuje eksport.',
 'invalid or unsupported Samsung SEF trailer':'Nie można bezpiecznie zachować struktury metadanych Samsung SEF.',
 'unsupported Samsung SEF record':'Plik zawiera nieobsługiwany rekord Samsung SEF.',
 'unsupported multi-picture JPEG':'Ten JPEG zawiera nieobsługiwany układ obrazów MPF.',
 'invalid MPF image index':'Indeks MPF zawiera nieprawidłowe długości lub przesunięcia obrazów.',
 'unsupported or inconsistent HDR gain map metadata':'Nie można bezpiecznie zachować metadanych mapy HDR w tym JPEG.',
 'crop cannot be mapped losslessly to the HDR gain map':'Kadr nie pasuje dokładnie do siatki mapy HDR. Zmień kadr i sprawdź podgląd odbitki.',
 'invalid or unsupported Photoshop image resources':'Nie można bezpiecznie przetworzyć metadanych Photoshop.',
 'invalid or unsupported extended XMP':'Rozszerzone metadane XMP są niespójne lub mają nieobsługiwaną strukturę.',
 'unsupported XMP thumbnail':'Eksport nie obsługuje osadzonej miniatury XMP.',
 'unsupported XMP dimension syntax':'Nie można bezpiecznie zaktualizować wymiarów zdjęcia w metadanych XMP.'
}
export function message(e:unknown){
 const text=e instanceof Error?e.message:String(e)
 return text.split('\n').map(line=>Object.hasOwn(jpegErrors,line)?jpegErrors[line]:line).join(' ')
}

export function needsAdjustment(p:Photo,strip:boolean){
 return strip && !p.Error && p.NeedsFit
}
