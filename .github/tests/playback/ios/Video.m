// An isolated iPhone simulator. Check the noise-free reference signals during
// playback at the AVPlayer audio tap, and obtain decoded video pixel buffers.
#import <UIKit/UIKit.h>
#import <AVFoundation/AVFoundation.h>
#import <MediaToolbox/MediaToolbox.h>
#import <stdatomic.h>
#import <math.h>

// The audio queue can drain after AVPlayer has closed an item. Every item
// has its own counters, including an untouched control slot for live HLS.
static atomic_long hits440[5], hits880[5], examined[5];
static int slots[4]={0,1,2,3};
struct Format { AudioStreamBasicDescription asbd; int slot; };
static void tapInit(MTAudioProcessingTapRef tap,void *info,void **store) {
    struct Format *state=calloc(1,sizeof(struct Format));
    state->slot=*(const int *)info;
    *store=state;
}
static void tapFree(MTAudioProcessingTapRef tap) { free(MTAudioProcessingTapGetStorage(tap)); }
static void prepare(MTAudioProcessingTapRef tap,CMItemCount maxFrames,const AudioStreamBasicDescription *format) {
    ((struct Format *)MTAudioProcessingTapGetStorage(tap))->asbd=*format;
}
static void releaseTap(MTAudioProcessingTapRef tap) {}
// Count energy in narrow frequency bands on short PCM windows. Counting
// zero crossings across a whole buffer with a gap at a seek can turn an
// 880 Hz signal with half a buffer of silence into a false 440 Hz result.
static int toneWindow(const double *values, int n, double rate) {
    double ca=2*cos(2*M_PI*440/rate), cb=2*cos(2*M_PI*880/rate);
    double a=0, b=0, a2=0, b2=0, power=0;
    for (int i=0; i<n; ++i) {
        double v=values[i];
        double na=v+ca*a-a2, nb=v+cb*b-b2;
        a2=a; a=na;
        b2=b; b=nb;
        power+=v*v;
    }
    if (power < n*0.0001) return 0;
    double scoreA=2*(a*a+a2*a2-ca*a*a2)/(n*power);
    double scoreB=2*(b*b+b2*b2-cb*b*b2)/(n*power);
    if (scoreA>0.65 && scoreA>8*scoreB) return 440;
    if (scoreB>0.65 && scoreB>8*scoreA) return 880;
    return 0;
}
static void process(MTAudioProcessingTapRef tap,CMItemCount frames,MTAudioProcessingTapFlags flags,
                    AudioBufferList *buffers,CMItemCount *returned,MTAudioProcessingTapFlags *outFlags) {
    if (MTAudioProcessingTapGetSourceAudio(tap,frames,buffers,outFlags,NULL,returned)!=noErr) {
        *returned=0;
        return;
    }
    const struct Format *state=MTAudioProcessingTapGetStorage(tap);
    const AudioStreamBasicDescription f=state->asbd;
    if (*returned<200 || !buffers->mNumberBuffers || f.mFormatID!=kAudioFormatLinearPCM) return;
    AudioBuffer b=buffers->mBuffers[0];
    if (!b.mData || f.mBytesPerFrame==0 || b.mDataByteSize/f.mBytesPerFrame<*returned) return;
    double window[512];
    int n=0;
    for (CMItemCount i=0;i<*returned;i++) {
        const void *base=(const char *)b.mData+i*f.mBytesPerFrame;
        if ((f.mFormatFlags & kAudioFormatFlagIsFloat) && f.mBitsPerChannel==32) window[n++]=*(const float *)base;
        else if (f.mBitsPerChannel==16) window[n++]=*(const int16_t *)base/32768.0;
        else return;
        if (n==512 || (i+1==*returned && n>=256)) {
            int signal=toneWindow(window,n,f.mSampleRate);
            atomic_fetch_add(&examined[state->slot],n);
            if (signal==440) atomic_fetch_add(&hits440[state->slot],n);
            if (signal==880) atomic_fetch_add(&hits880[state->slot],n);
            n=0;
        }
    }
}

@interface Playback : UIResponder<UIApplicationDelegate,AVPlayerItemLegibleOutputPushDelegate>
@property(nonatomic,strong) UIWindow *window;
@property(nonatomic,strong) AVPlayer *player;
@property(nonatomic,strong) AVPlayerItemLegibleOutput *sub;
@property(nonatomic,strong) AVPlayerItemVideoOutput *video;
@property(nonatomic,strong) AVMediaSelectionGroup *group;
@property(nonatomic,strong) NSMutableString *log;
@property(nonatomic,strong) NSTimer *timer;
@property(nonatomic,copy) NSString *seen;
@property(nonatomic) int sample, phase, ticks, frames;
@property(nonatomic) double pauseAt, firstFrameClock, measureAt;
@property(nonatomic) long baseHits, baseExamined;
@property(nonatomic,strong) AVPlayerLayer *layer;
@property(nonatomic,strong) NSArray<AVMediaSelectionOption *> *full;
@property(nonatomic) NSUInteger choice;
@end

@implementation Playback
- (void)write:(NSString*)msg {
    [self.log appendFormat:@"%@\n",msg];
    NSURL *docs = [NSFileManager.defaultManager URLsForDirectory:NSDocumentDirectory inDomains:NSUserDomainMask].firstObject;
    [self.log writeToURL:[docs URLByAppendingPathComponent:@"status.txt"] atomically:YES encoding:NSUTF8StringEncoding error:nil];
}
- (BOOL)application:(UIApplication *)application didFinishLaunchingWithOptions:(NSDictionary *)options {
    self.window=[[UIWindow alloc] initWithFrame:UIScreen.mainScreen.bounds];
    self.window.rootViewController=[[UIViewController alloc] init];
    [self.window makeKeyAndVisible];
    self.log=[NSMutableString string];
    [self open];
    return YES;
}
- (void)open {
    if (self.sample==5) { [self write:@"IPHONE_AV_PASS"]; return; }
    self.seen=@"";
    self.phase=self.ticks=self.frames=0;
    self.firstFrameClock=-1;
    NSString *name=@[@"movie0",@"movie1",@"episode0",@"episode1",@"live"][self.sample];
    BOOL live=self.sample==4;
    NSURL *url=live?[NSURL URLWithString:@"http://127.0.0.1:28980/channel.m3u8"]:
                    [NSBundle.mainBundle URLForResource:name withExtension:@"mp4"];
    if(!url){ [self write:@"FAIL missing local media"]; return; }
    AVURLAsset *asset=[AVURLAsset URLAssetWithURL:url options:nil];
    AVPlayerItem *item=[AVPlayerItem playerItemWithAsset:asset];
    if (!live) {
        AVAssetTrack *track=[asset tracksWithMediaType:AVMediaTypeAudio].firstObject;
        if (!track) { [self write:@"FAIL no audio track"]; return; }
        AVMutableAudioMixInputParameters *ip=[AVMutableAudioMixInputParameters audioMixInputParametersWithTrack:track];
        // MediaToolbox uses a 4-byte packed ABI. Set function pointers on
        // the stack so arm64 does not emit unaligned pointer relocations.
        MTAudioProcessingTapCallbacks cb={0};
        cb.version=kMTAudioProcessingTapCallbacksVersion_0;
        cb.clientInfo=&slots[self.sample];
        cb.init=tapInit;
        cb.finalize=tapFree;
        cb.prepare=prepare;
        cb.unprepare=releaseTap;
        cb.process=process;
        MTAudioProcessingTapRef tap=NULL;
        if(MTAudioProcessingTapCreate(kCFAllocatorDefault,&cb,kMTAudioProcessingTapCreationFlag_PostEffects,&tap)!=noErr) {
            [self write:@"FAIL audio tap"]; return;
        }
        ip.audioTapProcessor=tap;
        CFRelease(tap);
        AVMutableAudioMix *mix=[AVMutableAudioMix audioMix];
        mix.inputParameters=@[ip];
        item.audioMix=mix;
        self.group=[asset mediaSelectionGroupForMediaCharacteristic:AVMediaCharacteristicLegible];
        self.sub=[[AVPlayerItemLegibleOutput alloc] init];
        [self.sub setDelegate:self queue:dispatch_get_main_queue()];
        [item addOutput:self.sub];
    }
    self.video=[[AVPlayerItemVideoOutput alloc] initWithPixelBufferAttributes:
                  @{(id)kCVPixelBufferPixelFormatTypeKey:@(kCVPixelFormatType_32BGRA)}];
    [item addOutput:self.video];
    self.player=[AVPlayer playerWithPlayerItem:item];
    self.player.appliesMediaSelectionCriteriaAutomatically=NO;
    self.layer=[AVPlayerLayer playerLayerWithPlayer:self.player];
    UIView *view=self.window.rootViewController.view;
    self.layer.frame=view.bounds;
    [view.layer addSublayer:self.layer];
    self.player.automaticallyWaitsToMinimizeStalling=NO;
    [self write:[NSString stringWithFormat:@"OPEN %@ options=%lu",name,(unsigned long)self.group.options.count]];
    self.timer=[NSTimer scheduledTimerWithTimeInterval:0.09 target:self selector:@selector(check:) userInfo:nil repeats:YES];
}
- (void)legibleOutput:(AVPlayerItemLegibleOutput *)output didOutputAttributedStrings:(NSArray<NSAttributedString *> *)strings nativeSampleBuffers:(NSArray *)samples forItemTime:(CMTime)time {
    if (output==self.sub && strings.count>0) self.seen=strings.firstObject.string;
}
- (void)check:(NSTimer *)timer {
    AVPlayerItem *item=self.player.currentItem;
    BOOL live=self.sample==4;
    int which=self.sample%2;
    double t=CMTimeGetSeconds(item.currentTime);
    self.ticks++;
    if (item.status==AVPlayerItemStatusFailed || self.ticks>400) {
        [timer invalidate];
        [self write:[NSString stringWithFormat:@"FAIL phase=%d t=%.2f frames=%d audio=%ld/%ld cue=%@ status=%ld %@",
            self.phase,t,self.frames,atomic_load(&hits440[self.sample]),atomic_load(&hits880[self.sample]),self.seen,(long)item.status,item.error]];
        return;
    }
    if(item.status!=AVPlayerItemStatusReadyToPlay) return;
    if(self.phase==0) {
        if (!live) {
            // AVPlayer can generate a second, forced-only variant for each
            // tx3g track. Address the two normal renditions independently.
            NSMutableArray *options=[NSMutableArray array];
            for (AVMediaSelectionOption *o in self.group.options) {
                BOOL forced=[o hasMediaCharacteristic:AVMediaCharacteristicContainsOnlyForcedSubtitles];
                [self write:[NSString stringWithFormat:@"OPTION %@ forced=%d",o.displayName,forced]];
                if (!forced) [options addObject:o];
            }
            if (options.count!=2) { [self write:@"FAIL missing subtitle choices"]; [timer invalidate]; return; }
            self.full=options;
            self.choice=which;
            [item selectMediaOption:nil inMediaSelectionGroup:self.group];
        }
        [self.player play];
        self.phase=live?1:10;
        return;
    }
    if ([self.video hasNewPixelBufferForItemTime:item.currentTime]) {
        CVPixelBufferRef buffer=[self.video copyPixelBufferForItemTime:item.currentTime itemTimeForDisplay:NULL];
        if (buffer) {
            if (CVPixelBufferGetWidth(buffer)==320 && CVPixelBufferGetHeight(buffer)==180) self.frames++;
            CVPixelBufferRelease(buffer);
        }
    }
    if (live) {
        if (self.frames>0 && isfinite(t) && self.firstFrameClock<0) self.firstFrameClock=t;
        if (self.frames>=55 && self.firstFrameClock>=0 && t-self.firstFrameClock>=7 && CMTIME_IS_INDEFINITE(item.duration)) {
            [self write:[NSString stringWithFormat:@"LIVE advance=%.3f",t-self.firstFrameClock]];
            [self close];
        }
        return;
    }
    long pcm=which?atomic_load(&hits880[self.sample]):atomic_load(&hits440[self.sample]);
    NSString *prefix=[NSString stringWithFormat:@"%@-%@-",self.sample<2?@"movie":@"episode",which?@"B":@"A"];
    BOOL right=[self.seen containsString:prefix];
    if (self.phase==10 && t>0.85 && self.frames>3) {
        self.seen=@"";
        [item selectMediaOption:self.full[self.choice] inMediaSelectionGroup:self.group];
        self.phase=1;
        return;
    }
    if (self.phase==1 && t>1.3 && pcm>16000 && right && self.frames>=6) {
        self.measureAt=t;
        self.baseExamined=atomic_load(&examined[self.sample]);
        self.baseHits=pcm;
        self.phase=11;
        return;
    }
    // Require uninterrupted playback before testing the four transitions.
    // Retain the separate whole-item checks, including intervals at seeks.
    if (self.phase==11 && t-self.measureAt>=8.0 && right && self.frames>=50) {
        long frames=atomic_load(&examined[self.sample])-self.baseExamined;
        long correct=pcm-self.baseHits;
        [self write:[NSString stringWithFormat:@"STEADY seconds=%.3f correct=%ld total=%ld",t-self.measureAt,correct,frames]];
        if (frames<300000 || 100*correct<95*frames) {
            [self write:@"FAIL missing steady signal"]; [timer invalidate]; return;
        }
        [self write:[NSString stringWithFormat:@"MATCH choice=%lu cue=%@",(unsigned long)self.choice,self.seen]];
        [self.player pause];
        [item selectMediaOption:nil inMediaSelectionGroup:self.group];
        self.phase=2;
        self.pauseAt=t;
        self.ticks=0;
    } else if (self.phase==2 && self.ticks>7) {
        if (fabs(t-self.pauseAt)>0.2 || [item.currentMediaSelection selectedMediaOptionInMediaSelectionGroup:self.group]!=nil) {
            [self write:@"FAIL pause/off"]; [timer invalidate]; return;
        }
        self.seen=@"";
        [self.player play];
        self.phase=20;
    } else if (self.phase==20 && t>self.pauseAt+1.15) {
        if (self.seen.length) { [self write:@"FAIL text while disabled"]; [timer invalidate]; return; }
        [self write:@"OFF confirmed after resume"];
        [item selectMediaOption:self.full[self.choice] inMediaSelectionGroup:self.group];
        self.phase=21;
    } else if (self.phase==21 && right) {
        [self write:[NSString stringWithFormat:@"REOPEN cue=%@",self.seen]];
        self.seen=@"";
        [self.player seekToTime:CMTimeMake(18,1) toleranceBefore:kCMTimeZero toleranceAfter:kCMTimeZero];
        self.phase=3;
    } else if(self.phase==3 && t>=18.5 && t<24 && right && [self.seen hasSuffix:[NSString stringWithFormat:@"%02d",2*(int)(t/2)]]) {
        self.seen=@"";
        [self write:[NSString stringWithFormat:@"FORWARD t=%.2f",t]];
        [self.player seekToTime:CMTimeMake(4,1) toleranceBefore:kCMTimeZero toleranceAfter:kCMTimeZero];
        self.phase=4;
    } else if(self.phase==4 && t>=4.6 && t<10 && right && [self.seen hasSuffix:[NSString stringWithFormat:@"%02d",2*(int)(t/2)]]) {
        [self close];
    }
}
- (void)close {
    [self.timer invalidate];
    [self.player pause];
    [self write:[NSString stringWithFormat:@"STOP sample=%d frames=%d pcm440=%ld pcm880=%ld cue=%@",
        self.sample,self.frames,atomic_load(&hits440[self.sample]),atomic_load(&hits880[self.sample]),self.seen]];
    long a=atomic_load(&hits440[self.sample]),b=atomic_load(&hits880[self.sample]);
    long total=atomic_load(&examined[self.sample]);
    [self write:[NSString stringWithFormat:@"EXAMINED samples=%ld",total]];
    if (self.sample==4 ? (a!=0 || b!=0 || total!=0) :
        (self.sample%2==0 ? (a<48000 || b*20>a || 4*a<3*total) : (b<48000 || a*20>b || 4*b<3*total))) {
        [self write:@"FAIL unexpected signal on isolated audio tap"];
        return;
    }
    [self.player replaceCurrentItemWithPlayerItem:nil];
    [self.layer removeFromSuperlayer]; self.layer=nil; self.full=nil;
    self.player=nil; self.sub=nil; self.group=nil; self.video=nil;
    self.sample++;
    [self open];
}
@end
int main(int argc,char **argv) {
    @autoreleasepool { return UIApplicationMain(argc,argv,nil,NSStringFromClass(Playback.class)); }
}
