package org.vivoapk.verification;

import android.app.Activity;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.SurfaceView;
import androidx.media3.common.*;
import androidx.media3.common.text.Cue;
import androidx.media3.common.text.CueGroup;
import androidx.media3.exoplayer.*;
import androidx.media3.exoplayer.trackselection.DefaultTrackSelector;

// Use Jellyfin Android 2.7.3's selection by embedded position on the same
// Media3 version. No network permissions, user media, or real credentials.
public final class Proof extends Activity implements Player.Listener {
    private static final String TAG = "VivoProof";
    private final Handler timer = new Handler(Looper.getMainLooper());
    private ExoPlayer player;
    private DefaultTrackSelector selector;
    private final int[] expected = {21,22,-1,34,21};
    private int step = -1;
    private boolean frame, audio, pending;

    @Override public void onCreate(Bundle b) {
        super.onCreate(b);
        SurfaceView view = new SurfaceView(this);
        setContentView(view);
        selector = new DefaultTrackSelector(this);
        DefaultRenderersFactory renderers = new DefaultRenderersFactory(this)
                .setEnableDecoderFallback(true)
                .setExtensionRendererMode(DefaultRenderersFactory.EXTENSION_RENDERER_MODE_ON);
        player = new ExoPlayer.Builder(this,renderers).setTrackSelector(selector).build();
        player.setVideoSurfaceView(view);
        player.addListener(this);
        player.setMediaItem(MediaItem.fromUri("asset:///episode.mp4"));
        player.prepare();
        player.play();
        timer.postDelayed(() -> { if (step < expected.length) fail("timeout " + step); }, 45000);
    }

    private void fail(String what) {
        Log.e(TAG,"FAIL " + what);
        timer.removeCallbacksAndMessages(null);
        player.stop();
    }

    @Override public void onPlayerError(PlaybackException e) { fail(e.getErrorCodeName()); }
    @Override public void onRenderedFirstFrame() { frame = true; }
    @Override public void onIsPlayingChanged(boolean value) {
        if (value && step == -1) {
            step = 0;
            timer.postDelayed(this::choose, 700);
        }
    }

    private void choose() {
        Tracks tracks = player.getCurrentTracks();
        int nAudio = 0, nText = 0;
        for (Tracks.Group group : tracks.getGroups()) {
            if (group.getType() == C.TRACK_TYPE_AUDIO && group.isSupported()) nAudio++;
            if (group.getType() == C.TRACK_TYPE_TEXT && group.isSupported()) nText++;
        }
        audio = player.getAudioFormat() != null && MimeTypes.AUDIO_E_AC3.equals(player.getAudioFormat().sampleMimeType);
        Log.i(TAG, "step="+step+" audio="+nAudio+" text="+nText+" activeEac3="+audio+" frame="+frame);
        if (!frame || !audio || nAudio!=5 || nText!=30) { fail("missing track support"); return; }
        int index = expected[step];
        DefaultTrackSelector.Parameters.Builder options = selector.buildUponParameters();
        options.clearOverridesOfType(C.TRACK_TYPE_TEXT);
        options.setTrackTypeDisabled(C.TRACK_TYPE_TEXT, index < 0);
        if (index >= 0) {
            Tracks.Group group = tracks.getGroups().get(index);
            if (group.getType()!=C.TRACK_TYPE_TEXT) { fail("group "+index); return; }
            options.addOverride(new TrackSelectionOverride(group.getMediaTrackGroup(),0));
        }
        pending = true;
        selector.setParameters(options);
        if (step == 4) player.seekTo(18000);
        if (index < 0) timer.postDelayed(() -> {
            if (player.getCurrentTracks().isTypeSelected(C.TRACK_TYPE_TEXT) ||
                    !player.getCurrentCues().cues.isEmpty()) fail("off");
            else done();
        },1400);
    }

    @Override public void onCues(CueGroup group) {
        if (!pending || step<0 || step>=expected.length || expected[step]<0) return;
        for (Cue cue : group.cues) {
            if (("TRACK-"+expected[step]+"-OK").contentEquals(String.valueOf(cue.text))
                    && (step!=4 || player.getCurrentPosition()>=18000)) {
                done();
                break;
            }
        }
    }

    private void done() {
        pending = false;
        Log.i(TAG,"OK index="+expected[step]+" ms="+player.getCurrentPosition());
        if (++step == expected.length) {
            Log.i(TAG,"PASS_EMULATOR_MEDIA3");
            timer.removeCallbacksAndMessages(null);
        } else timer.postDelayed(this::choose,600);
    }

    @Override public void onDestroy() {
        timer.removeCallbacksAndMessages(null);
        player.release();
        super.onDestroy();
    }
}
