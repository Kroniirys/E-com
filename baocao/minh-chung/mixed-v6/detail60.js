import http from 'k6/http';
import {check} from 'k6';
export const options={scenarios:{detail:{executor:'constant-arrival-rate',rate:Number(__ENV.RATE),timeUnit:'1s',duration:'60s',preAllocatedVUs:40,maxVUs:100}}};
const url='http://127.0.0.1:52485/api/v1/products/'+__ENV.ID+'?view='+__ENV.VIEW;
export default function(){
 const r=http.get(url);
 check(r,{'correct product':v=>v.status===200&&v.json('data.id')===__ENV.ID});
}
export function handleSummary(s){return {stdout:JSON.stringify(s.metrics,null,2)}}
