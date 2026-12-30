import http from 'k6/http'
import {check} from 'k6'
const mode=__ENV.MODE||'auto'
export const options={vus:Number(__ENV.VUS||10),duration:__ENV.DURATION||'5s',thresholds:{checks:['rate==1']}}
export default function(){
const r=http.post((__ENV.URL||'http://host.docker.internal:'+(mode==='direct'?8788:8787))+'/v1/chat/completions',JSON.stringify({model:mode==='auto'?'stratos-auto':'mock-pro',max_tokens:256,messages:[{role:'user',content:'ping'}],stream:mode==='stream'}),{headers:{Authorization:'Bearer demo','Content-Type':'application/json','X-Shadow':String(mode==='shadow')}})
check(r,{'complete':x=>x.status===200&&x.body.includes(mode==='stream'?'[DONE]':'STRATOS')})
}
