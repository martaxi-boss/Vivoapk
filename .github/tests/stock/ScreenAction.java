package org.example.vivoapkscreenproof;

import android.app.Activity;
import android.app.Instrumentation;
import android.app.UiAutomation;
import android.accessibilityservice.AccessibilityServiceInfo;
import android.graphics.Rect;
import android.os.Bundle;
import android.os.SystemClock;
import android.view.InputDevice;
import android.view.MotionEvent;
import android.view.accessibility.AccessibilityNodeInfo;
import java.text.Normalizer;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/** Post-login accessibility test of one original player popup in a synthetic emulator.
 * Self-targeting instrumentation: no code or test package is injected into Jellyfin.
 * Never reads input fields, headers, app data, logs, requests or private screens.
 */
public final class ScreenAction extends Instrumentation {
 static final String APP="org.jellyfin.mobile.debug";
 Bundle options; UiAutomation ui;
 public void onCreate(Bundle b){super.onCreate(b);options=b;start();}
 long now(){return SystemClock.uptimeMillis();}
 void sleep(long t){SystemClock.sleep(t);}
 String norm(CharSequence x){return x==null?"":Normalizer.normalize(x,Normalizer.Form.NFD).replaceAll("\\p{M}","").toLowerCase(Locale.ROOT).trim();}
 List<AccessibilityNodeInfo> nodes(){
  ArrayList<AccessibilityNodeInfo> out=new ArrayList<>();AccessibilityNodeInfo root=ui.getRootInActiveWindow();
  ArrayDeque<AccessibilityNodeInfo> q=new ArrayDeque<>();
  if(root!=null && APP.contentEquals(root.getPackageName()==null?"":root.getPackageName()))q.add(root);
  // A fresh test instrumentation can briefly have no active accessibility root;
  // process only windows owned by the original app, never IME, launcher or our own.
  if(q.isEmpty())for(android.view.accessibility.AccessibilityWindowInfo w:ui.getWindows()){
   AccessibilityNodeInfo candidate=w.getRoot();
   if(candidate!=null && APP.contentEquals(candidate.getPackageName()==null?"":candidate.getPackageName()))q.add(candidate);
  }
  while(!q.isEmpty() && out.size()<1600){
   AccessibilityNodeInfo n=q.removeFirst();if(n.isPassword()||n.isEditable())continue;
   if(n.isVisibleToUser())out.add(n);
   for(int i=0;i<n.getChildCount();i++){AccessibilityNodeInfo child=n.getChild(i);if(child!=null)q.add(child);}
  }return out;
 }
 AccessibilityNodeInfo id(List<AccessibilityNodeInfo> ns,String id){
  String expected=APP+":id/"+id;
  for(AccessibilityNodeInfo n:ns)if(expected.equals(n.getViewIdResourceName()))return n;
  return null;
 }
 void gesture(float x,float y){
  long t=now();
  for(int action:new int[]{MotionEvent.ACTION_DOWN, MotionEvent.ACTION_UP}){
   MotionEvent e=MotionEvent.obtain(t,now(),action,x,y,0);e.setSource(InputDevice.SOURCE_TOUCHSCREEN);
   ui.injectInputEvent(e,true);e.recycle();if(action==MotionEvent.ACTION_DOWN)sleep(65);
  }
 }
 void click(AccessibilityNodeInfo n){
  if(n.isClickable() && n.performAction(AccessibilityNodeInfo.ACTION_CLICK))return;
  Rect r=new Rect();n.getBoundsInScreen(r);if(r.isEmpty())throw new IllegalStateException("empty visible control");gesture(r.exactCenterX(),r.exactCenterY());
 }
 String kind(AccessibilityNodeInfo n){
  // Match only the fixed language and Off entries from this test; report no UI content.
  if(n.getClassName()==null || !(n.getClassName().toString().contains("Text") || n.getClassName().toString().contains("Radio") || n.getClassName().toString().contains("MenuItem")))return "";
  String s=norm(n.getText());if(s.isEmpty())s=norm(n.getContentDescription());
  if(s.equals("none")||s.equals("off")||s.equals("disabled"))return "off";
  if(s.contains("portugu")||s.matches("^(port|por|pt)([^a-z].*)?$"))return "pt";
  if(s.contains("polish")||s.startsWith("pol "))return "pl";
  if(s.contains("romanian")||s.startsWith("rum ")||s.startsWith("ron "))return "ro";
  if(s.contains("english")||s.contains("ingles")||s.matches("^(eng|en)([^a-z].*)?$"))return "en";
  return "";
 }
 String runTest(){
  String wanted=options.getString("select","");
  if(!("pt".equals(wanted)||"en".equals(wanted)||"pl".equals(wanted)||"ro".equals(wanted)||"pt2".equals(wanted)||"off".equals(wanted)))return "invalid-selection";
  ui=getUiAutomation();AccessibilityServiceInfo ai=ui.getServiceInfo();
  ai.flags|=AccessibilityServiceInfo.FLAG_REPORT_VIEW_IDS|AccessibilityServiceInfo.FLAG_RETRIEVE_INTERACTIVE_WINDOWS;
  ui.setServiceInfo(ai);int x=Integer.parseInt(options.getString("x","0")),y=Integer.parseInt(options.getString("y","0"));
  List<AccessibilityNodeInfo> ns=nodes();AccessibilityNodeInfo player=id(ns,"player_view");
  long readyUntil=now()+5500;
  while(player==null && now()<readyUntil){sleep(85);ns=nodes();player=id(ns,"player_view");}
  if(player==null)return "no-official-player";
  Rect bounds=new Rect();player.getBoundsInScreen(bounds);if(!bounds.contains(x,y))return "coordinate-outside-player";
  AccessibilityNodeInfo button=id(ns,"subtitles_button");
  boolean sawControls=false;
  for(int attempt=0;button==null && attempt<3;attempt++){
   gesture(x,y);
   long end=now()+1800;
   while(now()<end){ns=nodes();button=id(ns,"subtitles_button");if(button!=null)break;
    sawControls|=id(ns,"fullscreen_switcher")!=null || id(ns,"speed_button")!=null || id(ns,"quality_button")!=null || id(ns,"exo_play_pause")!=null;
    sleep(55);
   }
  }
  if(button==null)return "no-caption-button-other-controls-"+sawControls;
  click(button);long end=now()+6200;boolean off=false,pt=false,en=false;
  int scrolls=0;boolean firstPage=false;
  Rect previous=null;long stationarySince=0;
  while(now()<end){
   ns=nodes();AccessibilityNodeInfo selected=null;
   AccessibilityNodeInfo list=null;int portuguese=0;
   for(AccessibilityNodeInfo n:ns)if(n.isScrollable())list=n;
   for(AccessibilityNodeInfo n:ns){String k=kind(n);off|="off".equals(k);pt|="pt".equals(k);en|="en".equals(k);if("pt".equals(k))portuguese++;
    if(selected==null && (wanted.equals(k) || ("pt2".equals(wanted) && "pt".equals(k) && portuguese==2)))selected=n;}
   if(off && (pt||en))firstPage=true;
   if(selected!=null && (firstPage || list!=null)){
    // The popup animates and reuses rows during a scroll. Hitting a stale
    // coordinate can send the first language instead of the Off action.
    Rect row=new Rect();selected.getBoundsInScreen(row);
    if(row.isEmpty() || !selected.isEnabled()){previous=null;sleep(75);continue;}
    if(!row.equals(previous)){previous=row;stationarySince=now();sleep(90);continue;}
    if(now()-stationarySince<280){sleep(90);continue;}
    String expected="pt2".equals(wanted)?"pt":wanted;
    if(!selected.refresh() || !selected.isVisibleToUser() || !expected.equals(kind(selected))){
     previous=null;sleep(90);continue;
    }
    Rect fresh=new Rect();selected.getBoundsInScreen(fresh);
    if(!row.equals(fresh)){previous=null;continue;}
    // Prefer the accessibility action on the row, not a tap on a text
    // child's stale bounds. Never activate the list or the player itself.
    AccessibilityNodeInfo control=selected;
    for(int depth=0;control!=null && depth<4 && !control.isScrollable();depth++){
     if(control.isClickable() && control.isEnabled() &&
        control.performAction(AccessibilityNodeInfo.ACTION_CLICK))
      return "selected-"+wanted+"-via-native-popup";
     control=control.getParent();
    }
    gesture(fresh.exactCenterX(),fresh.exactCenterY());
    return "selected-"+wanted+"-via-native-popup";
   }
   previous=null;
   if(list!=null && scrolls<6 && (en||pt||off)){
    list.performAction("off".equals(wanted)||"en".equals(wanted) ? AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD : AccessibilityNodeInfo.ACTION_SCROLL_FORWARD);
    scrolls++;sleep(380);
   }
   sleep(60);
  }
  return "button-without-matching-popup-off"+off+"-pt"+pt+"-en"+en;
 }
 public void onStart(){
  Bundle result=new Bundle();
  try{result.putString("result",runTest());}
  catch(Throwable e){result.putString("result","error-type-"+e.getClass().getSimpleName());}
  finish(Activity.RESULT_OK,result);
 }
}
