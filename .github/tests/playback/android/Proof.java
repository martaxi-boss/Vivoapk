package org.vivoapk.verification;

import android.app.Activity;
import android.content.Context;
import android.content.pm.PackageManager;
import android.os.*;
import android.util.Log;
import android.view.SurfaceView;
import androidx.media3.common.*;
import androidx.media3.common.audio.AudioProcessor;
import androidx.media3.common.text.Cue;
import androidx.media3.exoplayer.*;
import androidx.media3.exoplayer.audio.*;
import androidx.media3.exoplayer.trackselection.DefaultTrackSelector;
import java.nio.*;
import java.util.ArrayList;

// Disposable player probe. Read actual integer PCM at the AudioSink input,
// independently from the selected track label. Never record the microphone.
public final class Proof extends Activity implements Player.Listener {
    private static final String TAG = "VivoProof";
    private final Handler timer = new Handler(Looper.getMainLooper());
    private final Meter meter = new Meter();
    private ExoPlayer player;
    private DefaultTrackSelector selector;
    private SurfaceView surface;
    private boolean done;
    private final String[] titles = {"movie", "episode", "live"};
    private int item, phase;
    private long clock, started, frames, before, windowStart;
    private volatile long presented;

    private static final class Meter implements TeeAudioProcessor.AudioBufferSink {
        int rate, channels, encoding;
        volatile long a, b;
        public void flush(int hz, int ch, int format) {
            rate = hz; channels = ch; encoding = format;
        }
        public void handleBuffer(ByteBuffer data) {
            if (encoding != C.ENCODING_PCM_16BIT || channels < 1) return;
            ShortBuffer s = data.duplicate().order(ByteOrder.nativeOrder()).asShortBuffer();
            int n = s.remaining()/channels;
            if (n < 400) return;
            double power = 0;
            int up = 0;
            short last = 0;
            for (int i=0; i<n; i++) {
                short y = s.get(i*channels);
                power += (double)y*y;
                if (y>0 && last<=0) up++;
                last = y;
            }
            if (Math.sqrt(power/n)<300) return;
            double hz = (double)up*rate/n;
            if (Math.abs(hz-440)<130) a+=n;
            else if (Math.abs(hz-880)<130) b+=n;
        }
    }

    @Override public void onCreate(Bundle b) {
        super.onCreate(b);
        boolean tv = getPackageManager().hasSystemFeature(PackageManager.FEATURE_LEANBACK);
        Log.i(TAG, "LEANBACK="+tv+" API="+Build.VERSION.SDK_INT);
        if (tv!=getIntent().getBooleanExtra("television",false)) { fail("wrong platform"); return; }
        surface = new SurfaceView(this);
        setContentView(surface);
        open();
    }

    private void open() {
        selector = new DefaultTrackSelector(this);
        // The default locale of a hosted AVD can select English over the
        // container default for MP4. Request the initial Portuguese track.
        selector.setParameters(selector.buildUponParameters().setPreferredAudioLanguage("pt"));
        DefaultRenderersFactory factory = new DefaultRenderersFactory(this) {
            @Override protected AudioSink buildAudioSink(Context c, boolean floats, boolean params) {
                return new DefaultAudioSink.Builder(c).setAudioProcessors(
                    new AudioProcessor[]{new TeeAudioProcessor(meter)}).build();
            }
        };
        player = new ExoPlayer.Builder(this,factory).setTrackSelector(selector).build();
        player.setVideoSurfaceView(surface);
        player.setVideoFrameMetadataListener((pts,time,format,mediaFormat) -> presented++);
        player.addListener(this);
        player.setMediaItem(MediaItem.fromUri(item==2 ? "http://127.0.0.1:28980/channel.m3u8"
                : item==0 ? "asset:///movie.mkv" : "asset:///episode.mp4"));
        player.prepare();
        player.play();
        next(0);
        timer.postDelayed(this::tick,120);
    }

    private void next(int n) {
        phase=n;
        started=SystemClock.elapsedRealtime();
        frames=presented;
        clock=player.getCurrentPosition();
        before=(phase==2||phase==3) ? meter.b : meter.a;
    }
    private void select(int audio, int sub) {
        ArrayList<Tracks.Group> a=new ArrayList<>(), s=new ArrayList<>();
        for (Tracks.Group g: player.getCurrentTracks().getGroups()) {
            if (g.getType()==C.TRACK_TYPE_AUDIO && g.isSupported()) a.add(g);
            if (g.getType()==C.TRACK_TYPE_TEXT && g.isSupported()) s.add(g);
        }
        if (a.size()!=2 || s.size()!=2) throw new IllegalStateException("available="+a.size()+"/"+s.size());
        DefaultTrackSelector.Parameters.Builder options=selector.buildUponParameters();
        options.clearOverridesOfType(C.TRACK_TYPE_AUDIO).clearOverridesOfType(C.TRACK_TYPE_TEXT);
        options.addOverride(new TrackSelectionOverride(a.get(audio).getMediaTrackGroup(),0));
        options.setTrackTypeDisabled(C.TRACK_TYPE_TEXT, sub<0);
        if (sub>=0) options.addOverride(new TrackSelectionOverride(s.get(sub).getMediaTrackGroup(),0));
        selector.setParameters(options);
    }
    private boolean cue(String which) {
        for (Cue c: player.getCurrentCues().cues) {
            String marker=String.valueOf(c.text);
            if (!marker.startsWith(titles[item]+"-"+which+"-")) continue;
            int second=Integer.parseInt(marker.substring(marker.length()-2));
            long offset=player.getCurrentPosition()-second*1000L;
            if (offset>=-120 && offset<2150) return true;
        }
        return false;
    }
    // getCurrentPosition() alone is relative to the sliding HLS window.
    private long liveOffset() {
        return player.getCurrentTimeline().getWindow(player.getCurrentMediaItemIndex(),
                new Timeline.Window()).getPositionInFirstPeriodMs();
    }
    private void tick() {
        if (done) return;
        try {
            long pos=player.getCurrentPosition(), elapsed=SystemClock.elapsedRealtime()-started;
            boolean moving=presented-frames>=8 && player.isPlaying();
            if (elapsed>35000) {
                fail("timeout "+item+" step="+phase+" pos="+pos+" PCM="+meter.a+"/"+meter.b+" frames="+presented);
                return;
            }
            if (phase==0 && moving && pos>600) {
                if (item!=2 && meter.a-before<=12000) {
                    select(0,-1);
                    next(7);
                    timer.postDelayed(this::tick,120);
                    return;
                }
                if (item==2 && meter.a-before<=12000) { timer.postDelayed(this::tick,120); return; }
                if (item==2) {
                    if(!player.isCurrentMediaItemLive()) { fail("static live"); return; }
                    windowStart=liveOffset();
                    next(5);
                } else { select(0,0); next(1); }
            } else if (phase==7 && moving && meter.a-before>12000) {
                select(0,0);
                next(1);
            } else if (phase==1 && moving && cue("A") && meter.a-before>8000) {
                Log.i(TAG,titles[item]+" A PCM440 captions-A ms="+pos);
                select(1,1);
                player.seekTo(18000);
                next(2);
            } else if (phase==2 && moving && pos>=18400 && cue("B") && meter.b-before>16000) {
                Log.i(TAG,titles[item]+" B PCM880 captions-B seek ms="+pos);
                select(1,-1);
                next(3);
            } else if (phase==3 && moving && pos>clock+700 && !player.getCurrentTracks().isTypeSelected(C.TRACK_TYPE_TEXT)
                    && player.getCurrentCues().cues.isEmpty() && meter.b-before>8000) {
                player.pause();
                next(4);
            } else if (phase==4 && elapsed>=650) {
                if (player.isPlaying() || Math.abs(pos-clock)>180) { fail("pause drift"); return; }
                Log.i(TAG,titles[item]+" subtitles-off pause=OK ms="+pos);
                select(0,0);
                player.seekTo(4000);
                player.play();
                next(6);
            } else if (phase==6 && moving && pos>=4600 && pos<16000 && cue("A") && meter.a-before>12000) {
                closeItem("back resume PCM440 captions-A");
                return;
            } else if (phase==5 && moving && elapsed>=7000 && presented-frames>=100
                    && player.isCurrentMediaItemLive() && meter.a-before>150000
                    && liveOffset()>windowStart && liveOffset()-windowStart+pos-clock>=7000) {
                closeItem("rolling HLS PCM440 advanceMs="+(liveOffset()-windowStart+pos-clock)+" windowShift="+(liveOffset()-windowStart));
                return;
            }
            timer.postDelayed(this::tick,120);
        } catch (Exception e) { fail(e.toString()); }
    }
    private void closeItem(String result) {
        player.stop();
        player.release();
        player=null;
        Log.i(TAG,"STOP "+titles[item]+" "+result+" framesTotal="+presented);
        if (++item<3) timer.postDelayed(this::open,400);
        else { done=true; Log.i(TAG,"PLAYBACK_ANDROID_PASS"); }
    }
    @Override public void onPlayerError(PlaybackException e) { fail(e.toString()); }
    private void fail(String why) {
        done=true;
        timer.removeCallbacksAndMessages(null);
        Log.e(TAG,"FAIL "+why);
        if (player!=null) player.stop();
    }
    @Override public void onDestroy() {
        timer.removeCallbacksAndMessages(null);
        if (player!=null) player.release();
        super.onDestroy();
    }
}
