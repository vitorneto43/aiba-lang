// A janela do Macaco no Mac. Liga o motor (macaco-motor), que roda só neste computador, e mostra a IDE.
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

@interface Janela : NSObject <NSWindowDelegate, WKNavigationDelegate, WKUIDelegate, WKDownloadDelegate>
@property(strong) NSWindow *janela;
@property(strong) WKWebView *tela;
@property(strong) NSTextField *aviso;
@property(strong) NSTask *motor;
@property(copy) NSString *origem;
@property(copy) void (^fechou)(Janela *);
@end

@implementation Janela
- (instancetype)initComArquivo:(NSString *)arq {
  self = [super init];
  NSRect q = NSMakeRect(0, 0, 1280, 820);
  self.janela = [[NSWindow alloc] initWithContentRect:q styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable backing:NSBackingStoreBuffered defer:NO];
  self.janela.releasedWhenClosed = NO;
  self.janela.title = @"Macaco";
  self.janela.minSize = NSMakeSize(420, 420);
  self.janela.backgroundColor = [NSColor colorWithSRGBRed:14 / 255. green:27 / 255. blue:23 / 255. alpha:1];
  self.janela.appearance = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
  self.janela.delegate = self;
  WKWebViewConfiguration *c = [WKWebViewConfiguration new];
  c.preferences.javaScriptCanOpenWindowsAutomatically = YES;
  self.tela = [[WKWebView alloc] initWithFrame:q configuration:c];
  self.tela.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
  self.tela.navigationDelegate = self;
  self.tela.UIDelegate = self;
  self.tela.hidden = YES;
  [self.janela.contentView addSubview:self.tela];
  self.aviso = [NSTextField labelWithString:@"Abrindo o Macaco..."];
  self.aviso.font = [NSFont systemFontOfSize:18 weight:NSFontWeightMedium];
  self.aviso.textColor = NSColor.whiteColor;
  self.aviso.alignment = NSTextAlignmentCenter;
  self.aviso.frame = NSMakeRect(40, q.size.height / 2 - 20, q.size.width - 80, 40);
  self.aviso.autoresizingMask = NSViewWidthSizable | NSViewMinYMargin | NSViewMaxYMargin;
  [self.janela.contentView addSubview:self.aviso];
  NSRect v = NSScreen.mainScreen.visibleFrame;
  [self.janela setContentSize:NSMakeSize(MIN(1280, v.size.width - 20), MIN(820, v.size.height - 50))];
  [self.janela center];
  [self.janela makeKeyAndOrderFront:nil];
  [self ligar:arq];
  return self;
}

- (void)ligar:(NSString *)arq {
  NSTask *t = [NSTask new];
  t.executableURL = [NSBundle.mainBundle.executableURL.URLByDeletingLastPathComponent URLByAppendingPathComponent:@"macaco-motor"];
  t.arguments = arq ? @[ arq ] : @[];
  NSMutableDictionary *e = [NSProcessInfo.processInfo.environment mutableCopy];
  e[@"AIBA_SEM_JANELA"] = @"1";
  if (!e[@"LANG"]) e[@"LANG"] = @"pt_BR.UTF-8";
  t.environment = e;
  t.standardInput = NSFileHandle.fileHandleWithNullDevice;
  NSPipe *s = [NSPipe pipe], *x = [NSPipe pipe];
  t.standardOutput = s;
  t.standardError = x;
  self.motor = t;
  __weak Janela *eu = self;
  t.terminationHandler = ^(NSTask *k) {
    NSData *d = k.terminationStatus ? [x.fileHandleForReading readDataToEndOfFile] : nil;
    NSString *m = d ? [[NSString alloc] initWithData:d encoding:NSUTF8StringEncoding] : @"";
    dispatch_async(dispatch_get_main_queue(), ^{
      if (eu.janela.visible) [eu falhou:m.length ? m : @"O motor do Macaco parou."];
    });
  };
  NSMutableData *lido = [NSMutableData data];
  s.fileHandleForReading.readabilityHandler = ^(NSFileHandle *h) {
    NSData *d = h.availableData;
    if (!d.length) { h.readabilityHandler = nil; return; }
    [lido appendData:d];
    NSString *u = [[NSString alloc] initWithData:lido encoding:NSUTF8StringEncoding];
    if (![u containsString:@"\n"]) return;
    h.readabilityHandler = nil;
    u = [u componentsSeparatedByString:@"\n"].firstObject;
    dispatch_async(dispatch_get_main_queue(), ^{
      NSURL *url = [NSURL URLWithString:u];
      if (!url) { [eu falhou:u]; return; }
      eu.origem = [NSString stringWithFormat:@"%@://%@:%@/", url.scheme, url.host, url.port];
      [eu.tela loadRequest:[NSURLRequest requestWithURL:url]];
    });
  };
  NSError *erro = nil;
  if (![t launchAndReturnError:&erro]) [self falhou:erro.localizedDescription];
}

- (void)falhou:(NSString *)m {
  self.tela.hidden = YES;
  self.aviso.hidden = NO;
  self.aviso.stringValue = @"O Macaco não abriu.";
  NSAlert *a = [NSAlert new];
  a.messageText = @"O Macaco não abriu";
  a.informativeText = [m stringByAppendingString:@"\n\nFeche e abra de novo. Se continuar, use pelo navegador: veigasoftwares.com.br/aiba/ide"];
  [a beginSheetModalForWindow:self.janela completionHandler:^(NSModalResponse r) { [self.janela close]; }];
}

- (void)windowWillClose:(NSNotification *)n {
  self.motor.terminationHandler = nil;
  [self.tela loadHTMLString:@"" baseURL:nil]; // o motor percebe que a tela fechou e sai sozinho
  if (self.fechou) self.fechou(self);
}

- (void)webView:(WKWebView *)w didFinishNavigation:(WKNavigation *)n {
  self.tela.hidden = NO;
  self.aviso.hidden = YES;
  [self.janela makeFirstResponder:self.tela];
}
- (void)webView:(WKWebView *)w didFailProvisionalNavigation:(WKNavigation *)n withError:(NSError *)e {
  if (e.code != NSURLErrorCancelled && e.code != 102) [self falhou:e.localizedDescription];
}
- (void)webViewWebContentProcessDidTerminate:(WKWebView *)w { [w reload]; }

// Só a IDE abre aqui dentro. Os outros endereços vão para o navegador.
- (void)webView:(WKWebView *)w decidePolicyForNavigationAction:(WKNavigationAction *)a decisionHandler:(void (^)(WKNavigationActionPolicy))ok {
  NSURL *u = a.request.URL;
  if (a.shouldPerformDownload) { ok(WKNavigationActionPolicyDownload); return; }
  BOOL web = [u.scheme isEqual:@"http"] || [u.scheme isEqual:@"https"] || [u.scheme isEqual:@"mailto"];
  if (web && a.targetFrame.isMainFrame && ![u.absoluteString hasPrefix:self.origem]) {
    [NSWorkspace.sharedWorkspace openURL:u];
    ok(WKNavigationActionPolicyCancel);
    return;
  }
  ok(WKNavigationActionPolicyAllow);
}
- (void)webView:(WKWebView *)w decidePolicyForNavigationResponse:(WKNavigationResponse *)r decisionHandler:(void (^)(WKNavigationResponsePolicy))ok {
  ok(r.canShowMIMEType ? WKNavigationResponsePolicyAllow : WKNavigationResponsePolicyDownload);
}
- (WKWebView *)webView:(WKWebView *)w createWebViewWithConfiguration:(WKWebViewConfiguration *)c forNavigationAction:(WKNavigationAction *)a windowFeatures:(WKWindowFeatures *)f {
  NSString *s = a.request.URL.scheme;
  if ([s isEqual:@"http"] || [s isEqual:@"https"] || [s isEqual:@"mailto"]) [NSWorkspace.sharedWorkspace openURL:a.request.URL];
  return nil;
}
- (void)webView:(WKWebView *)w navigationAction:(WKNavigationAction *)a didBecomeDownload:(WKDownload *)d { d.delegate = self; }
- (void)webView:(WKWebView *)w navigationResponse:(WKNavigationResponse *)a didBecomeDownload:(WKDownload *)d { d.delegate = self; }
- (void)download:(WKDownload *)d decideDestinationUsingResponse:(NSURLResponse *)r suggestedFilename:(NSString *)n completionHandler:(void (^)(NSURL *))ok {
  NSSavePanel *p = [NSSavePanel savePanel];
  p.nameFieldStringValue = n;
  [p beginSheetModalForWindow:self.janela completionHandler:^(NSModalResponse k) {
    if (k == NSModalResponseOK) [NSFileManager.defaultManager removeItemAtURL:p.URL error:nil]; // a própria janela já perguntou se pode trocar
    ok(k == NSModalResponseOK ? p.URL : nil);
  }];
}

- (void)webView:(WKWebView *)w runOpenPanelWithParameters:(WKOpenPanelParameters *)o initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(NSArray<NSURL *> *))ok {
  NSOpenPanel *p = [NSOpenPanel openPanel];
  p.allowsMultipleSelection = o.allowsMultipleSelection;
  p.canChooseDirectories = o.allowsDirectories;
  [p beginSheetModalForWindow:self.janela completionHandler:^(NSModalResponse r) { ok(r == NSModalResponseOK ? p.URLs : nil); }];
}
- (NSAlert *)pergunta:(NSString *)m cancelar:(BOOL)c {
  NSAlert *a = [NSAlert new];
  a.messageText = @"Macaco";
  a.informativeText = m;
  [a addButtonWithTitle:@"OK"];
  if (c) [a addButtonWithTitle:@"Cancelar"];
  return a;
}
- (void)webView:(WKWebView *)w runJavaScriptAlertPanelWithMessage:(NSString *)m initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(void))ok {
  [[self pergunta:m cancelar:NO] beginSheetModalForWindow:self.janela completionHandler:^(NSModalResponse r) { ok(); }];
}
- (void)webView:(WKWebView *)w runJavaScriptConfirmPanelWithMessage:(NSString *)m initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(BOOL))ok {
  [[self pergunta:m cancelar:YES] beginSheetModalForWindow:self.janela completionHandler:^(NSModalResponse r) { ok(r == NSAlertFirstButtonReturn); }];
}
- (void)webView:(WKWebView *)w runJavaScriptTextInputPanelWithPrompt:(NSString *)m defaultText:(NSString *)t initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(NSString *))ok {
  NSAlert *a = [self pergunta:m cancelar:YES];
  NSTextField *c = [[NSTextField alloc] initWithFrame:NSMakeRect(0, 0, 260, 24)];
  c.stringValue = t ?: @"";
  a.accessoryView = c;
  a.window.initialFirstResponder = c;
  [a beginSheetModalForWindow:self.janela completionHandler:^(NSModalResponse r) { ok(r == NSAlertFirstButtonReturn ? c.stringValue : nil); }];
}
@end

@interface App : NSObject <NSApplicationDelegate>
@property(strong) NSMutableArray<Janela *> *janelas;
@property BOOL pronto;
@end

@implementation App
- (void)abre:(NSString *)arq {
  Janela *j = [[Janela alloc] initComArquivo:arq];
  __weak App *eu = self;
  j.fechou = ^(Janela *k) { dispatch_async(dispatch_get_main_queue(), ^{ [eu.janelas removeObject:k]; }); };
  [self.janelas addObject:j];
  [NSApp activateIgnoringOtherApps:YES];
}
- (void)nova:(id)s { [self abre:nil]; }
- (void)recarrega:(id)s { for (Janela *j in self.janelas) if (j.janela.keyWindow) [j.tela reload]; }
- (void)site:(id)s { [NSWorkspace.sharedWorkspace openURL:[NSURL URLWithString:@"https://veigasoftwares.com.br/ide/"]]; }
- (void)zoom:(NSMenuItem *)i {
  for (Janela *j in self.janelas) if (j.janela.keyWindow) j.tela.pageZoom = i.tag ? MIN(2, MAX(.5, j.tela.pageZoom + i.tag * .1)) : 1;
}
- (void)applicationWillFinishLaunching:(NSNotification *)n {
  self.janelas = [NSMutableArray array];
  NSMenu *barra = [NSMenu new];
  NSMenu * (^menu)(NSString *) = ^(NSString *t) {
    NSMenuItem *i = [barra addItemWithTitle:t action:nil keyEquivalent:@""];
    i.submenu = [[NSMenu alloc] initWithTitle:t];
    return i.submenu;
  };
  NSMenu *m = menu(@"Macaco");
  [m addItemWithTitle:@"Sobre o Macaco" action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
  [m addItem:NSMenuItem.separatorItem];
  [m addItemWithTitle:@"Ocultar o Macaco" action:@selector(hide:) keyEquivalent:@"h"];
  [m addItemWithTitle:@"Encerrar o Macaco" action:@selector(terminate:) keyEquivalent:@"q"];
  m = menu(@"Arquivo");
  [m addItemWithTitle:@"Nova janela" action:@selector(nova:) keyEquivalent:@"N"];
  [m addItemWithTitle:@"Fechar janela" action:@selector(performClose:) keyEquivalent:@"W"];
  m = menu(@"Editar");
  [m addItemWithTitle:@"Desfazer" action:@selector(undo:) keyEquivalent:@"z"];
  [m addItemWithTitle:@"Refazer" action:@selector(redo:) keyEquivalent:@"Z"];
  [m addItem:NSMenuItem.separatorItem];
  [m addItemWithTitle:@"Recortar" action:@selector(cut:) keyEquivalent:@"x"];
  [m addItemWithTitle:@"Copiar" action:@selector(copy:) keyEquivalent:@"c"];
  [m addItemWithTitle:@"Colar" action:@selector(paste:) keyEquivalent:@"v"];
  [m addItemWithTitle:@"Selecionar tudo" action:@selector(selectAll:) keyEquivalent:@"a"];
  m = menu(@"Exibir");
  [m addItemWithTitle:@"Aumentar" action:@selector(zoom:) keyEquivalent:@"+"].tag = 1;
  [m addItemWithTitle:@"Diminuir" action:@selector(zoom:) keyEquivalent:@"-"].tag = -1;
  [m addItemWithTitle:@"Tamanho normal" action:@selector(zoom:) keyEquivalent:@"0"];
  [m addItemWithTitle:@"Recarregar" action:@selector(recarrega:) keyEquivalent:@""];
  NSMenuItem *cheia = [m addItemWithTitle:@"Tela cheia" action:@selector(toggleFullScreen:) keyEquivalent:@"f"];
  cheia.keyEquivalentModifierMask = NSEventModifierFlagCommand | NSEventModifierFlagControl;
  m = menu(@"Janela");
  [m addItemWithTitle:@"Minimizar" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
  NSApp.windowsMenu = m;
  m = menu(@"Ajuda");
  [m addItemWithTitle:@"Página do Macaco" action:@selector(site:) keyEquivalent:@""];
  NSApp.mainMenu = barra;
}
- (void)applicationDidFinishLaunching:(NSNotification *)n {
  self.pronto = YES;
  if (!self.janelas.count) [self abre:nil];
#ifdef PROVA
  [NSTimer scheduledTimerWithTimeInterval:12 repeats:NO block:^(NSTimer *t) {
    NSString *js = [NSString stringWithContentsOfFile:@"/tmp/prova.js" encoding:NSUTF8StringEncoding error:nil];
    [self.janelas.firstObject.tela callAsyncJavaScript:js arguments:nil inFrame:nil inContentWorld:WKContentWorld.pageWorld completionHandler:^(id r, NSError *e) {
      [[NSString stringWithFormat:@"%@", r ?: e] writeToFile:@"/tmp/prova-tela.txt" atomically:YES encoding:NSUTF8StringEncoding error:nil];
    }];
  }];
#endif
}
- (void)application:(NSApplication *)a openFiles:(NSArray<NSString *> *)f {
  for (NSString *s in f) [self abre:s];
  [a replyToOpenOrPrint:NSApplicationDelegateReplySuccess];
}
- (BOOL)applicationShouldHandleReopen:(NSApplication *)a hasVisibleWindows:(BOOL)v {
  if (!self.janelas.count) [self abre:nil];
  return YES;
}
- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)a { return YES; }
- (BOOL)applicationSupportsSecureRestorableState:(NSApplication *)a { return YES; }
@end

int main(void) {
  @autoreleasepool {
    NSApplication *a = NSApplication.sharedApplication;
    static App *d;
    d = [App new];
    a.delegate = d;
    [a setActivationPolicy:NSApplicationActivationPolicyRegular];
    [a run];
  }
  return 0;
}
