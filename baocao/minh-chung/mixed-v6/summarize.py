from pathlib import Path
import csv,json,statistics as stats
def metrics(folder):
 result=[]
 for f in sorted(folder.glob('*.json')):
  if not f.stem.startswith(('mix','read')) or not f.stat().st_size:continue
  mixed=f.stem.startswith('mix')
  levels=f.stem.split('-')
  workers=int(levels[1][1:]) if mixed else 1
  rate=750 if mixed else int(levels[1])
  flag=mixed or levels[2]=='true'
  m=json.loads(f.read_text())
  rows=[list(map(float,line.split('|'))) for line in f.with_suffix('.csv').read_text().splitlines()]
  if rows[-1][0]<60:continue
  def val(k,v='count'):return m.get(k,{}).get('values',{}).get(v,0)
  sel=min(range(len(rows)),key=lambda i:abs(rows[i][0]-60))
  a,b=rows[0],rows[sel]
  orders=int(val('created'))
  recorded=int(rows[-1][1]-a[1])
  reqs=int(val('http_reqs'))
  attempts=reqs-orders*2
  assert val('checks','fails')==0 and int(rows[-1][4]-a[4])==orders, f
  result.append(dict(trial=f.stem,workers=workers,rate=rate,view=flag,reqs=reqs,orders=orders,detail=attempts,recorded=recorded,missing=attempts-recorded if flag else 0,dropped=int(val('dropped_iterations')),errors=int(val('checks','fails')),p95=val('detail_ms' if mixed else 'http_req_duration','p(95)'),order95=val('order_ms','p(95)'),cpu_pct=round(100*(b[5]-a[5])/(b[0]-a[0]),2),rss_mib=max(x[6] for x in rows[:sel+1]),connections=int(max(x[3] for x in rows[:sel+1])),pending_max=int(max(x[2] for x in rows)),pending_end=int(rows[-1][2]),seconds=rows[-1][0]))
 return result
if __name__=='__main__':
 folder=Path(__file__).parent
 result=metrics(folder)
 with open(folder/'summary.csv','w') as file:
  w=csv.DictWriter(file,result[0].keys(),lineterminator='\n')
  w.writeheader()
  w.writerows(result)
 print(len(result),'trials')

