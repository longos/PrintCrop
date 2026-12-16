export type Photo={
 ID:number; Name:string; Format:string; Orientation:string; Status:string; Error:string
 W:number; H:number; X:number; Y:number; CW:number; CH:number
 NeedsFit:boolean; FitScale:number; FitW:number; FitH:number; Scale:number; StepX:number; StepY:number; Deviation:number
}
export type Progress={Stripped:boolean; Running:boolean; Cancelled:boolean; Total:number; Done:number; Results:{ID:number;Name:string;Error:string}[]}
export type Mode='grid'|'detail'|'proof'
export function call<T>(method:string,...args:unknown[]):Promise<T>{
 const w=window as unknown as {wails:{Call:{ByName:(name:string,...args:unknown[])=>Promise<T>}}}
 return w.wails.Call.ByName('main.Desktop.'+method,...args)
}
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
 'unsupported Motion Photo trailer':'To zdjęcie Motion Photo ma dołączony film. Aby zapisać samo zdjęcie, wybierz „Usuń dane prywatne”.',
 'invalid or unsupported Samsung SEF trailer':'Nie można bezpiecznie zachować struktury metadanych Samsung SEF.',
 'unsupported Samsung SEF record':'Plik zawiera nieobsługiwany rekord Samsung SEF. Aby zapisać samo zdjęcie, wybierz „Usuń dane prywatne”.',
 'unsupported multi-picture JPEG':'Ten JPEG zawiera nieobsługiwany układ obrazów MPF.',
 'invalid MPF image index':'Indeks MPF zawiera nieprawidłowe długości lub przesunięcia obrazów.',
 'unsupported or inconsistent HDR gain map metadata':'Nie można bezpiecznie zachować metadanych mapy HDR w tym JPEG.',
 'crop cannot be mapped losslessly to the HDR gain map':'Kadr nie pasuje dokładnie do siatki mapy HDR. Zmień kadr lub wybierz „Usuń dane prywatne”, aby zapisać samo zdjęcie.',
 'invalid or unsupported Photoshop image resources':'Nie można bezpiecznie przetworzyć metadanych Photoshop.',
 'invalid or unsupported extended XMP':'Rozszerzone metadane XMP są niespójne lub mają nieobsługiwaną strukturę.',
 'unsupported XMP thumbnail':'Eksport nie obsługuje osadzonej miniatury XMP.',
 'unsupported XMP dimension syntax':'Nie można bezpiecznie zaktualizować wymiarów zdjęcia w metadanych XMP.'
}
export function message(e:unknown){
 const text=e instanceof Error?e.message:String(e)
 return Object.hasOwn(jpegErrors,text)?jpegErrors[text]:text
}

export function needsAdjustment(p:Photo,strip:boolean){
 return strip && !p.Error && p.NeedsFit
}
