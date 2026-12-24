// XLSX без внешних зависимостей. Произвольный текст записывается только как inlineStr.
type Format = 'text'|'date'|'money'|'percent'|'hours'|'integer'|'note';
type RowStyle = 'brand'|'title'|'head'|'plain'|'total'|'net';
export type Cell = string | {v: string|number; style:Format};
type Chart = {col:1|2; parts:[string,number,number][]};
export type Sheet = {
  name:string; widths:number[]; merges:string[]; filter?:string; chart?:Chart;
  rows:{cells:Cell[]; height?:number; style?:RowStyle}[];
};

const ns = 'http://schemas.openxmlformats.org/';
const ss = ns+'spreadsheetml/2006/main';
const rel = ns+'officeDocument/2006/relationships';
const pkg = ns+'package/2006/relationships';
const art = ns+'drawingml/2006/';
const col = (n:number)=>String.fromCharCode(65+n);
const xml = (s:string)=>s.replace(/[\u0000-\u0008\u000b\u000c\u000e-\u001f\ufffe\uffff]/g,'')
  .replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;');
const literal = (s:string)=>xml(s.replace(/_x[\da-f]{4}_/gi,m=>'_x005F_'+m.slice(1)));

function archive(entries: Record<string,string>) {
  const enc=new TextEncoder(), chunks:Uint8Array[]=[], index:Uint8Array[]=[];
  const u16=(n:number)=>[n&255,n>>>8&255];
  const u32=(n:number)=>[...u16(n),...u16(n>>>16)];
  let offset=0, size=0;
  for(const [path,src] of Object.entries(entries)){
    const name=enc.encode(path), bytes=enc.encode(src);
    let crc=-1;
    for(const byte of bytes){
      crc^=byte;
      for(let i=0;i<8;i++) crc=(crc>>>1)^((crc&1)?0xedb88320:0);
    }
    const header=[...u16(20),...u16(0),...u16(0),...u16(0),...u16(33),...u32(~crc),
      ...u32(bytes.length),...u32(bytes.length),...u16(name.length),...u16(0)];
    const file=Uint8Array.from([...u32(0x04034b50),...header,...name]);
    const dir=Uint8Array.from([...u32(0x02014b50),...u16(20),...header,...u16(0),...u16(0),...u16(0),...u32(0),...u32(offset),...name]);
    chunks.push(file,bytes); index.push(dir);
    offset+=file.length+bytes.length; size+=dir.length;
  }
  const end=Uint8Array.from([...u32(0x06054b50),...u32(0),...u16(index.length),...u16(index.length),...u32(size),...u32(offset),...u16(0)]);
  const result=new Uint8Array(offset+size+end.length);
  let p=0;
  for(const chunk of [...chunks,...index,end]) {result.set(chunk,p);p+=chunk.length}
  return result;
}

const formats:Record<Format,number>={text:0,date:164,money:165,percent:166,hours:167,integer:1,note:0};
function styles() {
  const fonts = [['1D3247',10,0],['6EE7C6',10,1],['FFFFFF',17,1],['FFFFFF',10,1],
    ['075847',11,1],['435E72',10,0],['FFFFFF',11,1]];
  const fills = ['13243A','15685F','FFFFFF','F0F6F8','C6F4E5','E7EFF4','125949'];
  const codes=['dd.mm.yyyy hh:mm','#,##0.00" ₽";[Red](#,##0.00" ₽");0.00" ₽"','0.0%','0.00'];
  const xf=['<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>'];
  const cache=new Map<string,number>();
  function id(row:RowStyle, style:Format, stripe:boolean) {
    const [font,fill]=row==='brand'?[1,2]:row==='title'?[2,2]:row==='head'?[3,3]:
      row==='total'?[4,6]:row==='net'?[6,8]:style==='note'?[5,7]:[0,stripe?5:4];
    const align=style==='note'||style==='text'?'left':style==='date'?'center':'right';
    const key=[font,fill,formats[style],align].join('/');
    const known=cache.get(key);
    if(known!==undefined) return known;
    const idx=xf.length;
    xf.push('<xf numFmtId="'+formats[style]+'" fontId="'+font+'" fillId="'+fill+'" borderId="0" xfId="0" applyFont="1" applyFill="1" applyNumberFormat="1" applyAlignment="1">'+
      '<alignment horizontal="'+align+'" vertical="center" indent="'+(align==='center'?0:1)+'" wrapText="'+(align==='left'?1:0)+'"/></xf>');
    cache.set(key,idx);
    return idx;
  }
  function build() {
    return '<styleSheet xmlns="'+ss+'"><numFmts count="'+codes.length+'">'+
      codes.map((c,i)=>'<numFmt numFmtId="'+(164+i)+'" formatCode="'+xml(c)+'"/>').join('')+
      '</numFmts><fonts count="'+fonts.length+'">'+fonts.map(([color,size,bold])=>
        '<font>'+(bold?'<b/>':'')+'<sz val="'+size+'"/><color rgb="FF'+color+'"/><name val="Calibri"/></font>').join('')+
      '</fonts><fills count="'+(fills.length+2)+'"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>'+
      fills.map(color=>'<fill><patternFill patternType="solid"><fgColor rgb="FF'+color+'"/><bgColor indexed="64"/></patternFill></fill>').join('')+
      '</fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>'+
      '<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>'+
      '<cellXfs count="'+xf.length+'">'+xf.join('')+'</cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>';
  }
  return {id,build};
}

function page(s:Sheet,idx:number,st:ReturnType<typeof styles>) {
  const body=s.rows.map((row,i)=>{
    const data=row.cells.map((c,j)=>{
      const {v,style}=typeof c==='string'?{v:c,style:'text' as const}:c;
      const addr=col(j)+(i+1);
      const id=st.id(row.style??'plain',style,i%2===1);
      if(typeof v==='number'&&!Number.isFinite(v))throw Error('Недопустимое число '+addr);
      const open='<c r="'+addr+'" s="'+id+'"';
      return typeof v==='number'?open+'><v>'+v+'</v></c>':
        open+' t="inlineStr"><is><t xml:space="preserve">'+literal(v)+'</t></is></c>';
    }).join('');
    return '<row r="'+(i+1)+'" ht="'+(row.height??25)+'" customHeight="1">'+data+'</row>';
  }).join('');
  const freeze=idx?'<pane ySplit="4" topLeftCell="A5" activePane="bottomLeft" state="frozen"/><selection pane="bottomLeft" activeCell="A5" sqref="A5"/>':'';
  return '<worksheet xmlns="'+ss+'" xmlns:r="'+rel+'"><sheetPr><tabColor rgb="FF'+['118273','295984','C57930','7854AB'][idx]+'"/><pageSetUpPr fitToPage="1"/></sheetPr>'+
    '<dimension ref="A1:'+col(s.widths.length-1)+s.rows.length+'"/><sheetViews><sheetView showGridLines="0" zoomScale="90" workbookViewId="0">'+freeze+'</sheetView></sheetViews>'+
    '<sheetFormatPr defaultRowHeight="19"/><cols>'+s.widths.map((w,i)=>'<col min="'+(i+1)+'" max="'+(i+1)+'" width="'+w+'" customWidth="1"/>').join('')+
    '</cols><sheetData>'+body+'</sheetData>'+(s.filter?'<autoFilter ref="'+s.filter+'"/>':'')+
    '<mergeCells count="'+s.merges.length+'">'+s.merges.map(m=>'<mergeCell ref="'+m+'"/>').join('')+'</mergeCells>'+
    '<printOptions horizontalCentered="1"/><pageMargins left="0.3" right="0.3" top="0.4" bottom="0.45" header="0.2" footer="0.2"/>'+
    '<pageSetup paperSize="9" orientation="landscape" fitToWidth="1" fitToHeight="0"/>'+
    '<headerFooter><oddFooter>&amp;LWorkShift   /   Zufora&amp;R&amp;P</oddFooter></headerFooter>'+
    (s.chart?'<drawing r:id="rId1"/>':'')+'</worksheet>';
}

function drawing() {
  const point=(x:number,y:number)=>'<xdr:col>'+x+'</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>'+y+'</xdr:row><xdr:rowOff>0</xdr:rowOff>';
  return '<xdr:wsDr xmlns:xdr="'+art+'spreadsheetDrawing" xmlns:a="'+art+'main"><xdr:twoCellAnchor>'+
    '<xdr:from>'+point(4,4)+'</xdr:from><xdr:to>'+point(11,16)+'</xdr:to>'+
    '<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="2" name="Состав начислений"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr>'+
    '<xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm><a:graphic><a:graphicData uri="'+art+'chart">'+
    '<c:chart xmlns:c="'+art+'chart" xmlns:r="'+rel+'" r:id="rId1"/></a:graphicData></a:graphic></xdr:graphicFrame><xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>';
}
function chart({col:c,parts}:Chart) {
  const colors=['147A70','F3A841','3B76BF','8A68BE','DB635A','558133'];
  const ref=(j:number)=>"'Сводка'!$"+col(j)+'$5:$'+col(j)+'$'+(4+parts.length);
  const pts=(j:0|1|2)=>'<c:ptCount val="'+parts.length+'"/>'+parts.map((p,i)=>
    '<c:pt idx="'+i+'"><c:v>'+(j===0?xml(p[0]):p[j]/100)+'</c:v></c:pt>').join('');
  const solid=(color:string)=>'<a:solidFill><a:srgbClr val="'+color+'"/></a:solidFill>';
  return '<c:chartSpace xmlns:c="'+art+'chart" xmlns:a="'+art+'main"><c:lang val="ru-RU"/><c:chart><c:autoTitleDeleted val="1"/>'+
    '<c:plotArea><c:layout/><c:doughnutChart><c:varyColors val="1"/><c:ser><c:idx val="0"/><c:order val="0"/>'+
    parts.map((_,i)=>'<c:dPt><c:idx val="'+i+'"/><c:spPr>'+solid(colors[i])+'<a:ln w="15500">'+solid('FFFFFF')+'</a:ln></c:spPr></c:dPt>').join('')+
    '<c:cat><c:strRef><c:f>'+ref(0)+'</c:f><c:strCache>'+pts(0)+'</c:strCache></c:strRef></c:cat>'+
    '<c:val><c:numRef><c:f>'+ref(c)+'</c:f><c:numCache><c:formatCode>General</c:formatCode>'+pts(c)+'</c:numCache></c:numRef></c:val>'+
    '</c:ser><c:firstSliceAng val="270"/><c:holeSize val="62"/></c:doughnutChart></c:plotArea>'+
    '<c:legend><c:legendPos val="b"/><c:layout/><c:overlay val="0"/></c:legend><c:plotVisOnly val="1"/></c:chart>'+
    '<c:spPr>'+solid('FFFFFF')+'<a:ln><a:noFill/></a:ln></c:spPr></c:chartSpace>';
}
function links(items:string[][]) {
  return '<Relationships xmlns="'+pkg+'">'+items.map(([t,path],i)=>
    '<Relationship Id="rId'+(i+1)+'" Type="'+rel+'/'+t+'" Target="'+path+'"/>').join('')+'</Relationships>';
}
export function workbook(sheets:Sheet[]) {
  const st=styles(), files:Record<string,string>={};
  const tags:string[]=[];
  function put(path:string,kind:string,source:string) {
    files[path]=source;
    tags.push('<Override PartName="/'+path+'" ContentType="application/vnd.openxmlformats-officedocument.'+kind+'+xml"/>');
  }
  files['_rels/.rels']=links([['officeDocument','xl/workbook.xml']]);
  put('xl/workbook.xml','spreadsheetml.sheet.main','<workbook xmlns="'+ss+'" xmlns:r="'+rel+'"><sheets>'+
    sheets.map((s,i)=>'<sheet name="'+xml(s.name)+'" sheetId="'+(i+1)+'" r:id="rId'+(i+1)+'"/>').join('')+
    '</sheets></workbook>');
  files['xl/_rels/workbook.xml.rels']=links([...sheets.map((_,i)=>['worksheet','worksheets/sheet'+(i+1)+'.xml']),['styles','styles.xml']]);
  sheets.forEach((s,i)=>put('xl/worksheets/sheet'+(i+1)+'.xml','spreadsheetml.worksheet',page(s,i,st)));
  put('xl/styles.xml','spreadsheetml.styles',st.build());
  if(sheets[0].chart){
    files['xl/worksheets/_rels/sheet1.xml.rels']=links([['drawing','../drawings/drawing1.xml']]);
    put('xl/drawings/drawing1.xml','drawing',drawing());
    files['xl/drawings/_rels/drawing1.xml.rels']=links([['chart','../charts/chart1.xml']]);
    put('xl/charts/chart1.xml','drawingml.chart',chart(sheets[0].chart));
  }
  files['[Content_Types].xml']='<Types xmlns="'+ns+'package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>'+tags.join('')+'</Types>';
  return archive(files);
}
