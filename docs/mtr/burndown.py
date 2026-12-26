import matplotlib;matplotlib.use('Agg');import matplotlib.pyplot as plt,datetime as D,sys
from matplotlib.dates import DateFormatter,WeekdayLocator,MO
d=lambda *a:D.datetime(*a)
fig,ax=plt.subplots(figsize=(7.2,2.9),dpi=200);plt.rcParams['font.family']='DejaVu Sans'
x=[d(2026,12,28),d(2027,1,4),d(2027,1,11),d(2027,1,18),d(2027,1,25),d(2027,2,1),d(2027,2,8)]
h=[21.7,22.7,20.0,16.2,20.5,18.5];y=[119.5]
for v in h:y.append(max(0,round(y[-1]-v,1)))
y[-1]=0
ax.plot(x,y,'--',color='#777',lw=1.4,marker='o',ms=3.5,label='Plan from PA2')
ax.plot([d(2026,12,26,22,2),d(2026,12,26,22,36)],[119.5,103.7],color='black',lw=2.2,marker='s',ms=5,label='Actual: items finished')
z=[103.7,80.3,62.5,44.8,33.2,18.5,0]
ax.plot(x,z,':',color='black',lw=1.4,label='Revised plan')
ax.annotate('119.5 h at tag pa2',(d(2026,12,26,22),119.5),xytext=(d(2026,12,28,12),123),fontsize=8)
ax.annotate('103.7 h left,\nPB-02, 03, 04 done',(d(2026,12,26,22),103.7),xytext=(d(2026,12,24,6),78),fontsize=8,arrowprops=dict(arrowstyle='-',lw=.7))
ax.set_ylim(0,135);ax.set_xlim(d(2026,12,24),d(2027,2,10));ax.set_ylabel('Hours left',fontsize=9)
ax.xaxis.set_major_locator(WeekdayLocator(byweekday=MO));ax.xaxis.set_major_formatter(DateFormatter('%d %b'))
ax.tick_params(labelsize=8);ax.grid(axis='y',color='#ddd',lw=.6);[ax.spines[s].set_visible(False) for s in('top','right')]
ax.legend(frameon=False,fontsize=8,loc='upper right');fig.tight_layout();fig.savefig(sys.argv[1])
