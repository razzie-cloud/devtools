import {jsonTool, outputLimit, bounded} from './tools.js';
import {diffLines} from './vendor/diff/index.js';
import {hasExtension, loadExtension} from './extensions.js';
self.onmessage=async({data})=>{
 try{
  let result;
  if(hasExtension(data.tool)) result=await (await loadExtension(data.tool)).run(data.fields,data.action);
  else if(data.tool==='json') result=jsonTool(data.input,data.action,data.indent);
  else{
   for(const text of [data.input,data.right]){bounded(text,256<<10);if(text.split('\n').length>5000)throw Error('Diff is limited to 5,000 lines per side.');}
   const changes=diffLines(data.input,data.right,{timeout:1500,maxEditLength:10000});
   if(!changes)throw Error('Diff exceeded its work limit.');
   result={text:outputLimit(changes.map(c=>c.value.split(/(?<=\n)/).map(line=>(c.added?'+ ':c.removed?'− ':'  ')+line).join('')).join('')),warning:data.input===data.right?'No differences.':''};
  }
  self.postMessage({result});
 }catch(error){self.postMessage({error:error instanceof RangeError?'Input nesting or complexity exceeds the tool limit.':error.message});}
};
