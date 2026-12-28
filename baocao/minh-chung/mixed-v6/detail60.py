import os,subprocess as sp,time,json,urllib.request as u,urllib.error,pathlib,sys
D=pathlib.Path(os.environ['DAISY_BIN'])
db=os.environ['POSTGRES_DB']
def sql(query):return sp.check_output(['docker','exec','daisy28check-postgres-1','psql','-U','ecom','-d',db,'-Atc',query],text=True).strip()
env=os.environ.copy()
env['ID']=sql("select id from products where sku='BASE-CHAIR'")
api=int(os.environ['TEST_PID'])
def proc(pid):
 data=pathlib.Path('/proc/%d/stat'%pid).read_text().split()
 return (int(data[13])+int(data[14]))/os.sysconf('SC_CLK_TCK'),int(data[23])*os.sysconf('SC_PAGE_SIZE')/1048576
def snap():
 v=sql("select coalesce((select sum(views) from product_views where product_id='%s'),0),(select count(*) from outbox_events where published_at is null),(select count(*) from pg_stat_activity where datname=current_database() and pid<>pg_backend_pid()),(select count(*) from orders)"%env['ID'])
 a,b=proc(api);c,e=map(sum,zip(*(proc(w.pid) for w in workers)))
 print(round(time.monotonic()-start,3),v,round(a+c,3),round(b+e,2),file=csv,sep='|',flush=True)
 return int(v.split('|')[1])
for j,n in [(int(sys.argv[1]),int(sys.argv[2]))]:
 name='read%02d-%s-%s'%(j+1,env['RATE'],env['VIEW'])
 if j<int(os.getenv('SKIP','0')):continue
 workers=[]
 try:
  for i in range(n):
   workers.append(sp.Popen([D/'worker'],env={**os.environ,'WORKER_HTTP_ADDR':'127.0.0.1:'+str(52486+i)},stdout=sp.DEVNULL,stderr=sp.DEVNULL))
  time.sleep(2)
  u.urlopen('http://127.0.0.1:52485/api/v1/products/'+env['ID']).read()
  start=time.monotonic()
  csv=open(name+'.csv','w')
  while snap():time.sleep(1)
  print(name,flush=True)
  env['RUN']=name+'_'+str(int(time.time()))
  run=sp.Popen(['docker','run','--rm','-i','--network','host','-e','VIEW','-e','RATE','-e','ID','grafana/k6:latest','run','--quiet','-'],env=env,stdin=open('detail60.js'),stdout=open(name+'.json','w'))
  while run.poll() is None:snap();time.sleep(1)
  assert run.returncode==0
  for _ in range(10):
   if not snap():break
   time.sleep(1)
  csv.close()
  print(json.load(open(name+'.json')).get('checks'),flush=True)
 finally:
  for w in workers:w.terminate()
  for w in workers:w.wait()
