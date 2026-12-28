import http from 'k6/http';
import {check} from 'k6';
import {Trend, Counter} from 'k6/metrics';
const base='http://127.0.0.1:52485/api/v1';
const detail=new Trend('detail_ms'), order=new Trend('order_ms'), done=new Counter('created');
export const options={summaryTrendStats:['med','p(95)','max'],scenarios:{
  views:{executor:'constant-arrival-rate',rate:750,timeUnit:'1s',duration:'60s',preAllocatedVUs:40,maxVUs:100,exec:'view'},
  orders:{executor:'constant-arrival-rate',rate:1,timeUnit:'1s',duration:'60s',preAllocatedVUs:1,maxVUs:1,exec:'buy'}
}};
export function view(){
 const r=http.get(base+'/products/'+__ENV.ID+'?view=true');
 detail.add(r.timings.duration);
 check(r,{'view ok':v=>v.status===200&&v.json('data.id')===__ENV.ID});
}
export function buy(){
 const headers={'Content-Type':'application/json',Origin:'http://127.0.0.1:18126',Authorization:'Bearer '+__ENV.TOKEN};
 const cart=http.post(base+'/cart/items',JSON.stringify({product_id:__ENV.LAMP,quantity:1}),{headers});
 if(!check(cart,{'cart ok':v=>v.status===200||v.status===201}))return;
 const c=cart.json('data');
 headers['Idempotency-Key']='daisy_v6_'+__ENV.RUN+'_'+__VU+'_'+__ITER;
 const r=http.post(base+'/orders',JSON.stringify({address_id:__ENV.ADDR,cart_version:c.version,quote_hash:c.quote_hash,payment_method:'COD'}),{headers});
 order.add(r.timings.duration);
 if(check(r,{'order ok':v=>v.status===201}))done.add(1);
}
export function handleSummary(s){return {stdout:JSON.stringify(s.metrics,null,2)}}
