"""Compare decoded image and bitmap+canvas on the same synthetic JPEG, not phone scanout."""
from playwright.sync_api import sync_playwright
from browser_launch import launch_browser
import json
with sync_playwright() as p:
    b=launch_browser(p); page=b.new_page()
    result=page.evaluate("""async()=>{
      const c=document.createElement('canvas');c.width=1280;c.height=720;
      const ctx=c.getContext('2d');ctx.fillStyle='#326497';ctx.fillRect(0,0,1280,720);
      const blob=await new Promise(r=>c.toBlob(r,'image/jpeg',.68));
      let samples={img:[],bitmap:[]};
      for(let i=0;i<18;i++) for(const mode of (i%2?['img','bitmap']:['bitmap','img'])){
        const t=performance.now();
        if(mode==='bitmap'){if(typeof createImageBitmap!=='function')continue;
          const bit=await createImageBitmap(blob);try{ctx.drawImage(bit,0,0)}finally{bit.close()}}
        else{const url=URL.createObjectURL(blob);try{const im=new Image();im.src=url;
          await im.decode();ctx.drawImage(im,0,0)}finally{URL.revokeObjectURL(url)}}
        if(i>=2)samples[mode].push(+(performance.now()-t).toFixed(3));
      }
      return {scope:'Chromium decode and canvas draw submission, synthetic flat image, not display presentation',samples};
    }""");print(json.dumps(result));b.close()
