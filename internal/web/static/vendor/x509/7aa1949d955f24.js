/* esm.sh - @peculiar/utils@4.1.1/build/bytes/equal */
import{toUint8Array as o}from"./8b1d3ef1f942c5.js";function a(h,f,g={}){let t=o(h),e=o(f);if(!g.constantTime&&t.byteLength!==e.byteLength)return!1;let i=Math.max(t.byteLength,e.byteLength),r=t.byteLength^e.byteLength;for(let n=0;n<i;n++)r|=(t[n]??0)^(e[n]??0);return r===0}export{a as equal};
