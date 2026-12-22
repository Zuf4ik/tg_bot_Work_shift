// Минимальный XLSX без внешних зависимостей. Пользовательский текст записывается только как inlineStr.
function archive(entries:Record<string,string>) {
 const encoder=new TextEncoder();
 const files:number[]=[],index:number[]=[];
 function append(to:number[],bytes:Uint8Array){for(const x of bytes)to.push(x)}
 function u16(n:number){return [n&255,(n>>>8)&255]}
 function u32(n:number){return [...u16(n),...u16(n>>>16)]}
 for(const [path,xml] of Object.entries(entries)){
  const name=encoder.encode(path),data=encoder.encode(xml);
  let crc=-1;
  for(const byte of data){
   crc^=byte;
   for(let i=0;i<8;i++)crc=(crc>>>1)^((crc&1)?0xedb88320:0);
  }
  const header=[...u16(20),...u16(0),...u16(0),...u16(0),...u16(33),...u32(~crc),...u32(data.length),...u32(data.length),...u16(name.length),...u16(0)];
  index.push(...u32(0x02014b50),...u16(20),...header,...u16(0),...u16(0),...u16(0),...u32(0),...u32(files.length));
  append(index,name);
  files.push(...u32(0x04034b50),...header);
  append(files,name);append(files,data);
 }
 const n=Object.keys(entries).length;
 return new Uint8Array([...files,...index,...u32(0x06054b50),...u32(0),...u16(n),...u16(n),...u32(index.length),...u32(files.length),...u16(0)]);
}
export function workbook(rows:(string|number)[][]){
 const ss='http://schemas.openxmlformats.org/spreadsheetml/2006/main';
 const rel='http://schemas.openxmlformats.org/officeDocument/2006/relationships';
 const pkg='http://schemas.openxmlformats.org/package/2006/relationships';
 const kind='application/vnd.openxmlformats-officedocument.spreadsheetml.';
 const escape=(s:string)=>s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;');
 const body=rows.map((row,i)=>'<row r="'+(i+1)+'">'+row.map((v,j)=>{
  const addr=String.fromCharCode(65+j)+(i+1);
  return typeof v==='number'?'<c r="'+addr+'"><v>'+v+'</v></c>':'<c r="'+addr+'" t="inlineStr"><is><t>'+escape(v)+'</t></is></c>';
 }).join('')+'</row>').join('');
 return archive({
 '[Content_Types].xml':'<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="'+kind+'sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="'+kind+'worksheet+xml"/></Types>',
 '_rels/.rels':'<Relationships xmlns="'+pkg+'"><Relationship Id="rId1" Type="'+rel+'/officeDocument" Target="xl/workbook.xml"/></Relationships>',
 'xl/workbook.xml':'<workbook xmlns="'+ss+'" xmlns:r="'+rel+'"><sheets><sheet name="Зарплата" sheetId="1" r:id="rId1"/></sheets></workbook>',
 'xl/_rels/workbook.xml.rels':'<Relationships xmlns="'+pkg+'"><Relationship Id="rId1" Type="'+rel+'/worksheet" Target="worksheets/sheet1.xml"/></Relationships>',
 'xl/worksheets/sheet1.xml':'<worksheet xmlns="'+ss+'"><cols><col min="1" max="1" width="38" customWidth="1"/><col min="2" max="3" width="20" customWidth="1"/></cols><sheetData>'+body+'</sheetData></worksheet>'
 });
}
