// An isolated iOS Simulator app. Only the loopback test playlists are opened.
// No Jellyfin installation, production account, network service or device is used.
#import <UIKit/UIKit.h>
#import <AVFoundation/AVFoundation.h>
#import <WebKit/WebKit.h>

@interface Probe : UIResponder <UIApplicationDelegate, AVPlayerItemLegibleOutputPushDelegate, WKScriptMessageHandler>
@property(nonatomic,strong) WKWebView *webView;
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
@property(nonatomic) NSInteger expected;
@property(nonatomic,strong) NSString *cue;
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
    if (UIDevice.currentDevice.userInterfaceIdiom == UIUserInterfaceIdiomPad) {
        [self checkLandscape];
        return YES;
    }
    NSMutableArray *names = [NSMutableArray array];
#ifdef DUAL_PT
    self.expected = 30;
    for (NSString *format in @[@"", @"-fmp4"]) {
        NSString *name = [NSString stringWithFormat:@"long-jellyfin-expo-native%@",format];
        // Open fresh, initially disabled sessions for each Portuguese option.
        [names addObject:name];
        [names addObject:name];
    }
#else
    self.expected = 12;
    for (NSString *kind in @[@"movie", @"mp4movie", @"episode"]) {
        for (NSString *format in @[@"", @"-fmp4"]) {
            [names addObject:[NSString stringWithFormat:@"%@-jellyfin-expo-native%@",kind,format]];
        }
    }
#endif
    self.samples = names;
    [self log:[NSString stringWithFormat:@"IOS_SIMULATOR version=%@",UIDevice.currentDevice.systemVersion]];
    [self startNext];
    return YES;
}
- (void)checkLandscape {
    WKWebViewConfiguration *config = [WKWebViewConfiguration new];
    [config.userContentController addScriptMessageHandler:self name:@"landscape"];
    UIView *view = self.window.rootViewController.view;
    self.webView = [[WKWebView alloc] initWithFrame:view.bounds configuration:config];
    [view addSubview:self.webView];
    NSURL *file = [NSBundle.mainBundle URLForResource:@"landscape" withExtension:@"html"];
    if (!file) { [self log:@"FAIL missing layout"]; return; }
    [self.webView loadFileURL:file allowingReadAccessToURL:file];
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 20*NSEC_PER_SEC), dispatch_get_main_queue(), ^{
        if (self.webView) [self log:@"FAIL WebKit timeout"];
    });
}
- (void)userContentController:(WKUserContentController *)controller didReceiveScriptMessage:(WKScriptMessage *)message {
    if (!message.frameInfo.isMainFrame || ![message.name isEqualToString:@"landscape"]) return;
    [controller removeScriptMessageHandlerForName:@"landscape"];
    [self.webView removeFromSuperview];
    self.webView = nil;
    if (![message.body isEqual:@"landscape-ok"]) {
        [self log:[NSString stringWithFormat:@"FAIL WebKit %@",message.body]];
        return;
    }
    if (UIDevice.currentDevice.userInterfaceIdiom == UIUserInterfaceIdiomPad) {
        [self log:@"IPAD_LANDSCAPE_WEBKIT=PASS windows=5"];
        return;
    }
    [self log:@"IOS_LANDSCAPE_WEBKIT=PASS windows=5"];
    [self log:@"IOS_AVPLAYER_ALL_PASS"];
}
- (void)startNext {
    if (self.next == self.samples.count) {
        [self checkLandscape];
        return;
    }
    NSString *name = self.samples[self.next];
    [self log:[NSString stringWithFormat:@"OPEN %@",name]];
    NSURL *url = [NSURL URLWithString:[NSString stringWithFormat:@"http://127.0.0.1:28768/%@/master.m3u8",name]];
    AVURLAsset *asset = [AVURLAsset URLAssetWithURL:url options:nil];
    [asset loadMediaSelectionGroupForMediaCharacteristic:AVMediaCharacteristicLegible completionHandler:^(AVMediaSelectionGroup *group, NSError *error) {
        dispatch_async(dispatch_get_main_queue(), ^{
            if (group.options.count != self.expected || !group.allowsEmptySelection) {
                [self log:[NSString stringWithFormat:@"FAIL tracks=%lu off=%d error=%@",(unsigned long)group.options.count, group.allowsEmptySelection,error]];
                return;
            }
            self.group = group;
            NSMutableArray *options = [NSMutableArray array];
            for (AVMediaSelectionOption *option in group.options) {
                if ([option.extendedLanguageTag hasPrefix:@"pt"] && option.isPlayable) {
                    [options addObject:option];
                }
            }
            NSUInteger index = (self.expected == 30 ? self.next % 2 : 0);
            if (options.count <= index) { [self log:@"FAIL missing playable Portuguese option"]; return; }
            self.portuguese = options[index];
            self.cue = (self.expected == 12 ? @"FIXTURE 10 por — tradução çã" :
                        (index == 0 ? @"TESTE PORTUGUES PT-01" : @"SEGUNDA LEGENDA BRASIL PT02"));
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
    self.seen = NO;
    for (NSAttributedString *line in strings) {
        if ([line.string containsString:self.cue]) self.seen = YES;
    }
}
- (void)check:(NSTimer *)timer {
    AVPlayerItem *item = self.player.currentItem;
    self.ticks++;
    AVMediaSelectionOption *selected = [item.currentMediaSelection selectedMediaOptionInMediaSelectionGroup:self.group];
    if (item.status == AVPlayerItemStatusFailed || self.ticks > 350) {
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
    // The TS startup variant returns to the original 1080p rendition
    // at 10.4167 seconds. Require the selected text to remain active beyond it.
    double seconds = CMTimeGetSeconds(item.currentTime);
    if (!self.seen || ![selected isEqual:self.portuguese] ||
        !isfinite(seconds) || seconds < (self.expected == 30 ? 13 : 1)) return;
    [timer invalidate];
    [self.player pause];
    [item selectMediaOption:nil inMediaSelectionGroup:self.group];
    [self log:[NSString stringWithFormat:@"IOS_AVPLAYER_CUE sample=%@ tracks=%ld off=true selected=%@ seconds=%.2f text=%@", self.samples[self.next], (long)self.expected, selected.extendedLanguageTag, seconds, self.cue]];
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
