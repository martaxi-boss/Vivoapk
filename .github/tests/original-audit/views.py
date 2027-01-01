"""Standard Web UI, test-only views. No UI captures, links or user data retained."""
import re,shutil,time
from playwright.sync_api import sync_playwright
from urllib.parse import urlparse
def run(base,user,pw,views,movies,shows,seasons,episodes,channels,items,call,uid):
 with sync_playwright() as pp:
  b=pp.chromium.launch(executable_path=shutil.which('google-chrome'),headless=True,args=['--autoplay-policy=no-user-gesture-required'])
  p=b.new_page(viewport={'width':1366,'height':768},locale='en-US')
  p.set_default_timeout(3900)
  p.route('**/*',lambda route:route.continue_() if route.request.url.startswith((base+'/', 'http://172.30.92.1:18642/','blob:','data:')) else route.abort())
  events=[]
  def req(x):
   path=urlparse(x.url).path.lower()
   if path.endswith(('/sessions/playing','/sessions/playing/stopped','/sessions/playing/progress')) and x.method=='POST':
    try:
     data=x.post_data_json
     events.append((path.split('/')[-1],data.get('PlayMethod',''),round(data.get('PositionTicks',0)/1e7,2)))
    except Exception:pass
  p.on('request',req)
  def route():
   return re.sub('[^a-zA-Z/!]','',urlparse(p.url).fragment.split('?')[0])[:36]
  def state(label):
   msg=p.evaluate("""() => {
    const visible=n=>!!(n.offsetHeight&&n.offsetWidth&&n.getClientRects().length);
    const uniq=a=>Array.from(new Set(a.filter(Boolean)));
    const text=n=>(n.title || n.getAttribute('aria-label')||n.innerText||'').trim().split('\\n')[0].slice(0,30);
    const list=k=>[...document.querySelectorAll(k)].filter(visible);
    return [uniq(list('button[role=tab],.emby-tab-button,h2,h1,.sectionTitle,.sectionTitleText').map(text)).slice(0,14),
      uniq(list('[data-type]').map(n=>n.getAttribute('data-type'))).slice(0,8),
      uniq(list('button,.button-link').map(text)).filter(s=>/play|resume|record|manual|sign in|channels|seasons|guide|episode|watch|continue|example|retry|error/i.test(s)).slice(0,12)]
    }""")
   print('UI',label,route(),str(msg).replace(pw,'-')[:420],flush=True)
  def first(sel,timeout=4200):
   loc=p.locator(sel).first
   loc.wait_for(state='visible',timeout=timeout)
   return loc
  def click(sel,timeout=4500): first(sel,timeout).click(timeout=3200)
  def named(regex):
   loc=p.get_by_text(re.compile(regex,re.I)).filter(visible=True).first
   loc.click(timeout=3600)
  def goes_home():
   p.goto(base+'/web/index.html#/home',wait_until='domcontentloaded')
   p.wait_for_timeout(2650)
  def home():
   if 'home' not in route().lower():goes_home()
   first('.card:visible, .homeSectionsContainer:visible,[data-type="CollectionFolder"]:visible',8000)
   p.wait_for_timeout(650)
  def card(row,mode='edge'):
   ident=row['Id'].replace('-','')
   assert re.fullmatch('[a-zA-Z0-9]+',ident)
   selectors=[f'[data-id="{ident}" i]',f'[data-itemid="{ident}" i]',f'[data-id="{row["Id"]}" i]']
   loc=p.locator(', '.join(x+':visible' for x in selectors)).first
   try:loc.wait_for(state='visible',timeout=4800)
   except Exception:
    print('BTN',row.get('Type'),'title')
    named('^'+re.escape(row['Name'])+'$');return
   if 'home' in route() and row.get('Type') in ('Movie','Episode'):
    print('NAV section',row.get('Type'),loc.evaluate('''n=>{for(let a=n;a;a=a.parentElement){let s=a.querySelector('h2,.sectionTitle,.sectionTitleText');if(s)return s.innerText.trim().slice(0,35)}return ''}'''))
   if mode=='resume':
    button=loc.locator('[data-action="resume" i], .cardOverlayFab-primary, button[data-action="play" i]').first
    loc.hover()
    if button.count():
     print('BTN',row.get('Type'),'overlay',button.get_attribute('data-action'))
     button.click(timeout=3400);return
    print('BTN',row.get('Type'),'no overlay')
   art=loc.locator('.cardImageContainer:visible,.listItemImage:visible').first
   tile=art if art.count() else loc
   tile.scroll_into_view_if_needed()
   p.wait_for_timeout(300)
   box=tile.bounding_box()
   x=box['x']+box['width']*.21;y=box['y']+box['height']*.30
   p.mouse.move(x,y);p.wait_for_timeout(320)
   target=p.evaluate("""([x,y])=>{let e=document.elementFromPoint(x,y);let n=e?.closest('[data-action]');return [e?.tagName,n?.getAttribute('data-action'),e?.closest('[data-type]')?.getAttribute('data-type')]}""",[x,y])
   print('BTN',row.get('Type'),mode,target)
   p.mouse.click(x,y)
  def play():
   if 'video' in route() or active():return
   for sel in ['button.btnPlay:visible, .mainDetailButtons .btnPlay:visible, button[is="emby-button"].button-play:visible','button[title="Play"]:visible, button[title^="Resume"]:visible']:
    try:click(sel,1000);return
    except Exception:pass
   named('^(Play|Resume)( from .*| S.*| Episode.*)?$')
  def active():
   return p.evaluate("""()=>[...document.querySelectorAll('video')].filter(v=>v.videoWidth>0&&v.readyState>1&&!v.paused).map(v=>[+v.currentTime.toFixed(2),v.videoWidth,v.videoHeight,isFinite(v.duration)?Math.round(v.duration):-1])""")
  def playing(kind,seek=False):
   start=time.monotonic()
   before=None
   while time.monotonic()-start<27:
    p.wait_for_timeout(350)
    a=active()
    if not a:continue
    if before is None:before=a[0][0]
    elif a[0][0]>before+.6:break
   else:
    state(kind+'-no-progress')
    print('EVENT',kind,events[-4:])
    raise RuntimeError('no-progress')
   print('PLAY',kind,route(),before,a[0])
   if kind.startswith('continue') and a[0][0]<240:raise RuntimeError('resume-reset')
   if seek:
    # Use the normal seekable media control. The original client reports progress.
    p.evaluate("""t=>{let v=[...document.querySelectorAll('video')].find(v=>v.videoWidth&&!v.paused); if(v&&v.duration>360)v.currentTime=t}""",734 if seek=="end" else 1 if seek=="begin" else 244)
    p.wait_for_timeout(2200)
    print('POSITION',kind,active())
   p.mouse.move(70,50)
   p.wait_for_timeout(250)
   try:click('button.btnBack:visible,button.headerButton.headerBackButton:visible,.videoOsdBackButton:visible,.btnClosePlayer:visible',1200);how='button'
   except Exception:p.evaluate('history.back()');how='browser'
   p.wait_for_timeout(2250)
   print('BACK',kind,how,route(),'active',bool(active()),'events',events[-6:]);events.clear()
   state(kind+'-back')
   assert not active()
  try:
   p.goto(base+'/web/index.html',wait_until='domcontentloaded')
   for _ in range(20):
    p.wait_for_timeout(500)
    if p.locator('input[type=password]:visible').count():break
    if p.get_by_text(re.compile('^(manual login|enter manually)$',re.I)).filter(visible=True).count():named('^(manual login|enter manually)$')
    elif p.get_by_text(user,exact=True).filter(visible=True).count():named('^'+user+'$')
   p.wait_for_timeout(1300)
   field=p.locator('input[autocomplete=username]:visible, input#txtManualName:visible,input[type=text]:visible')
   if field.count() and field.first.is_editable():field.first.fill(user)
   secret=first('input[type=password]:visible',8500)
   secret.fill(pw);p.wait_for_timeout(400)
   submit=p.locator('button[type=submit]:visible').filter(has_text=re.compile('sign in',re.I))
   if submit.count():submit.first.click()
   else:secret.press('Enter')
   first('[data-type="CollectionFolder"]:visible',20000)
   home();state('home')
  except Exception as e:
   print('LOGIN failed',type(e).__name__);state('login');raise SystemExit(4)
  def openlibrary(kind):
   home()
   library=next(v for v in views if str(v.get('CollectionType','')).lower()==kind)
   card(library)
   p.wait_for_timeout(2000)
   state(kind)
   menu=first('button[aria-controls="library-view-menu"]:visible',4300)
   current=menu.inner_text()
   menu.click();p.wait_for_timeout(650)
   names=p.locator('#library-view-menu [role="menuitem"]:visible').all_inner_texts()
   print('MENU',kind,current,names)
   if kind=='livetv':
    p.locator('#library-view-menu [role="menuitem"]:visible').filter(has_text=re.compile('^Channels$',re.I)).first.click()
   else:p.keyboard.press('Escape')
   p.wait_for_timeout(720)
  failures=[]
  for kind in ['movies','tvshows','livetv']:
   try:
    openlibrary(kind)
    if kind=='movies':
     card(movies[0]);p.wait_for_timeout(1500);state('movie-detail')
     play()
    elif kind=='tvshows':
     card(shows[0]);p.wait_for_timeout(1600);state('series-detail')
     try:card(seasons[0])
     except Exception:named('^Season 1$')
     p.wait_for_timeout(2150);state('season')
     if 'video' not in route():
      info=p.locator('button[title^="Info:"]:visible,button[aria-label^="Info:"]:visible').first
      if info.count():
       print('BTN Episode info');info.click()
      else:card(episodes[0])
      p.wait_for_timeout(2300);state('episode-detail')
     if not active() and 'video' not in route():play()
    else:
     p.wait_for_timeout(900);state('tv-channel-list')
     card(channels[0]);p.wait_for_timeout(2000);state('tv-click')
     if not active() and 'video' not in route():play()
    if kind=='tvshows':
     p.wait_for_timeout(3200)
     if not active() and 'details' in route() and not events:
      state('episode-play-on-details');play()
    playing(kind,kind!='livetv')
    if 'details' in route():
     p.evaluate('history.back()');p.wait_for_timeout(1920);state('second-back-'+kind)
     if kind=='livetv' and 'livetv' in route():
      card(channels[0],'resume');p.wait_for_timeout(1750);state('tv-button')
      # The channel overlay is itself Play. Loading the live stream can
      # finish after the menu is drawn. Wait for moving frames directly.
      playing('tv-button')
      assert 'livetv' in route()
   except Exception as e:
    failures.append(kind)
    print('RESULT',kind,'failed',type(e).__name__);state('failed-'+kind)
    p.goto(base+'/web/index.html',wait_until='domcontentloaded');p.wait_for_timeout(1300)
   saved=items('/UserItems/Resume',MediaTypes='Video')
   print('RESUME',kind,[(s.get('Type'),round(s.get('UserData',{}).get('PlaybackPositionTicks',0)/1e7,2)) for s in saved])
  goes_home();p.reload(wait_until='domcontentloaded');p.wait_for_timeout(4600);state('home-after')
  for kind,rows in [('film',movies),('episode',episodes)]:
   if not rows:continue
   try:
    home()
    card(rows[0]);p.wait_for_timeout(1450);state(kind+'-continue')
    if not active() and 'video' not in route():play()
    playing('continue-'+kind)
   except Exception as e:
    failures.append('continue-'+kind)
    print('RESULT',kind,'continue failed',type(e).__name__);state('continue-'+kind)
    goes_home()
  for kind,rows in [('film',movies),('episode',episodes)]:
   if not rows:continue
   try:
    home()
    card(rows[0],'resume');p.wait_for_timeout(1600);state(kind+'-overlay')
    if not active() and 'video' not in route():play()
    playing('continue-button-'+kind,'end' if kind=='episode' else False)
    if kind=='episode':
     p.wait_for_timeout(2200)
     nextup=items('/Shows/NextUp',SeriesId=shows[0]['Id'])
     print('NEXTUP after episode',[(e.get('ParentIndexNumber'),e.get('IndexNumber')) for e in nextup])
     print('RESUME after episode',[(v.get('Type'),v.get('IndexNumber')) for v in items('/UserItems/Resume',MediaTypes='Video')])
     p.reload(wait_until='domcontentloaded');p.wait_for_timeout(3600);state('after-episode')
   except Exception as e:
    failures.append('button-'+kind)
    print('RESULT',kind,'overlay failed',type(e).__name__);state('button-'+kind)
    goes_home()
  try:
   goes_home();p.reload(wait_until='domcontentloaded');p.wait_for_timeout(3600)
   card(movies[0]);p.wait_for_timeout(2000)
   def movie_position():
    entry=call('/Items/'+movies[0]['Id'],params={'UserId':uid},quiet=True) or call('/Users/'+uid+'/Items/'+movies[0]['Id'],quiet=True)
    return round((entry.get('UserData',{}).get('PlaybackPositionTicks') or 0)/1e7,2)
   point=movie_position()
   print('RESUME before-start-over',point)
   assert point>=240
   restart=p.locator('button.btnReplay[data-action=play]:visible').first
   if restart.count():
    restart.click()
    print('BTN restart play')
    playing('restart')
   else:
    print('BTN restart via manual seek')
    play()
    playing('restart-seek','begin')
   p.wait_for_timeout(1700)
   print('RESUME after-start-over',movie_position(),'in-row',any(v.get('Type')=='Movie' for v in items('/UserItems/Resume',MediaTypes='Video')))
   goes_home();p.reload(wait_until='domcontentloaded');p.wait_for_timeout(4100)
   state('home-after-restart')
  except Exception as e:
   print('RESULT restart failed',type(e).__name__);failures.append('restart')
  print('SUMMARY',len(failures),'routes missing',failures)
  b.close()
  if failures:raise SystemExit(5)
