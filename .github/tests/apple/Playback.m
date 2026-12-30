// An isolated iOS Simulator app. Only the six loopback test playlists are opened.
// No Jellyfin installation, production account, network service or device is used.
#import <UIKit/UIKit.h>
#import <AVFoundation/AVFoundation.h>

@interface Probe : UIResponder <UIApplicationDelegate, AVPlayerItemLegibleOutputPushDelegate>
@property(nonatomic,strong) UIWindow *window;
@property(nonatomic,strong) AVPlayer *player;
@property(nonatomic,strong) AVPlayerItemLegibleOutput *output;
@property(nonatomic,strong) AVMediaSelectionGroup *group;
@property(nonatomic,strong) AVMediaSelectionOption *portuguese;
@property(nonatomic,strong) NSMutableString *report;
@property(nonatomic,strong) NSArray<NSString *> *samples;
@property(nonatomic,strong) NSTimer *timer;
@property(nonatomic) NSUInteger next;
@property(nonatomic) int ticks;
@property(nonatomic) BOOL seen;
@property(nonatomic) BOOL started;
@end

@implementation Probe
- (void)log:(NSString *)line {
    [self.report appendFormat:@"%@\n",line];
    NSURL *docs = [NSFileManager.defaultManager URLsForDirectory:NSDocumentDirectory inDomains:NSUserDomainMask].firstObject;
    [self.report writeToURL:[docs URLByAppendingPathComponent:@"status.txt"] atomically:YES encoding:NSUTF8StringEncoding error:nil];
}
- (BOOL)application:(UIApplication *)application didFinishLaunchingWithOptions:(NSDictionary *)options {
    self.window = [[UIWindow alloc] initWithFrame:UIScreen.mainScreen.bounds];
    self.window.rootViewController = [[UIViewController alloc] init];
    [self.window makeKeyAndVisible];
    self.report = [NSMutableString string];
    NSMutableArray *names = [NSMutableArray array];
    for (NSString *kind in @[@"movie", @"mp4movie", @"episode"]) {
        for (NSString *format in @[@"", @"-fmp4"]) {
            [names addObject:[NSString stringWithFormat:@"%@-jellyfin-expo-native%@",kind,format]];
        }
    }
    self.samples = names;
    [self log:[NSString stringWithFormat:@"IOS_SIMULATOR version=%@",UIDevice.currentDevice.systemVersion]];
    [self startNext];
    return YES;
}
- (void)startNext {
    if (self.next == self.samples.count) {
        [self log:@"IOS_AVPLAYER_ALL_PASS"];
        return;
    }
    NSString *name = self.samples[self.next];
    [self log:[NSString stringWithFormat:@"OPEN %@",name]];
    NSURL *url = [NSURL URLWithString:[NSString stringWithFormat:@"http://127.0.0.1:28768/%@/master.m3u8",name]];
    AVURLAsset *asset = [AVURLAsset URLAssetWithURL:url options:nil];
    [asset loadMediaSelectionGroupForMediaCharacteristic:AVMediaCharacteristicLegible completionHandler:^(AVMediaSelectionGroup *group, NSError *error) {
        dispatch_async(dispatch_get_main_queue(), ^{
            if (group.options.count != 12 || !group.allowsEmptySelection) {
                [self log:[NSString stringWithFormat:@"FAIL tracks=%lu off=%d error=%@",(unsigned long)group.options.count, group.allowsEmptySelection,error]];
                return;
            }
            self.group = group;
            for (AVMediaSelectionOption *option in group.options) {
                if ([option.extendedLanguageTag hasPrefix:@"pt"] && option.isPlayable) {
                    self.portuguese = option;
                    break;
                }
            }
            if (!self.portuguese) { [self log:@"FAIL missing playable Portuguese option"]; return; }
            AVPlayerItem *item = [AVPlayerItem playerItemWithAsset:asset];
            self.output = [[AVPlayerItemLegibleOutput alloc] init];
            [self.output setDelegate:self queue:dispatch_get_main_queue()];
            [item addOutput:self.output];
            self.player = [[AVPlayer alloc] init];
            self.player.appliesMediaSelectionCriteriaAutomatically = NO;
            self.player.muted = YES;
            [self.player replaceCurrentItemWithPlayerItem:item];
            [item selectMediaOption:nil inMediaSelectionGroup:group];
            self.seen = NO;
            self.started = NO;
            self.ticks = 0;
            self.timer = [NSTimer scheduledTimerWithTimeInterval:0.1 target:self selector:@selector(check:) userInfo:nil repeats:YES];
        });
    }];
}
- (void)legibleOutput:(AVPlayerItemLegibleOutput *)output didOutputAttributedStrings:(NSArray<NSAttributedString *> *)strings nativeSampleBuffers:(NSArray *)samples forItemTime:(CMTime)time {
    if (self.output != output) return;
    for (NSAttributedString *line in strings) {
        if ([line.string containsString:@"FIXTURE 10 por"] && [line.string containsString:@"tradução"]) self.seen = YES;
    }
}
- (void)check:(NSTimer *)timer {
    AVPlayerItem *item = self.player.currentItem;
    self.ticks++;
    AVMediaSelectionOption *selected = [item.currentMediaSelection selectedMediaOptionInMediaSelectionGroup:self.group];
    if (item.status == AVPlayerItemStatusFailed || self.ticks > 220) {
        [timer invalidate];
        [self log:[NSString stringWithFormat:@"FAIL status=%ld time=%.2f selected=%@ cue=%d error=%@ log=%@",(long)item.status,CMTimeGetSeconds(item.currentTime),selected.extendedLanguageTag,self.seen,item.error,item.errorLog.events.lastObject]];
        return;
    }
    if (item.status != AVPlayerItemStatusReadyToPlay) return;
    if (!self.started) {
        self.started = YES;
        if (selected) { [timer invalidate]; [self log:@"FAIL unexpected initial selection"]; return; }
        [item selectMediaOption:self.portuguese inMediaSelectionGroup:self.group];
        [self.player play];
    }
    if (!self.seen || ![selected isEqual:self.portuguese] || CMTimeGetSeconds(item.currentTime)<1) return;
    [timer invalidate];
    [self.player pause];
    [item selectMediaOption:nil inMediaSelectionGroup:self.group];
    [self log:[NSString stringWithFormat:@"IOS_AVPLAYER_CUE sample=%@ tracks=12 off=true selected=%@ utf8=true", self.samples[self.next], selected.extendedLanguageTag]];
    [self.player replaceCurrentItemWithPlayerItem:nil];
    self.player = nil;
    self.output = nil;
    self.portuguese = nil;
    self.group = nil;
    self.next++;
    [self startNext];
}
@end

int main(int argc, char **argv) {
    @autoreleasepool { return UIApplicationMain(argc, argv, nil, NSStringFromClass(Probe.class)); }
}
