/* ZMath native game adapter. C17. No external engines, media or network.
 * Gameplay, interpolation, projection, raster math, colour and UI are in .zm.
 * The host owns two isolated state buffers and bounded writes to the frame.
 * Copyright 2026 Shafaet Brady Hussain. Apache-2.0. */
#include <stdio.h>
#include <stdlib.h>
#ifdef _WIN32
#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <wchar.h>
#include <io.h>
#include <fcntl.h>
#include <sys/stat.h>
#endif
#include "racer.h"

enum { W=640, H=360, N=64, HZ=60 };
static uint32_t pixels[W*H], reference[W*H];
static int64_t state[N];
static int initial_view,glow;
#include "glow.h"
static zmh_span snapshot(void) { return (zmh_span){state,N}; }

typedef struct {
    int begin,end;
    uint32_t *dst;
    zmh_result result;
    int stage;
} Band;
static int fill(void *user,int64_t y,int64_t a,int64_t b,int64_t rgb) {
    Band *job=user;
    if(!job || y<job->begin || y>=job->end || (uint64_t)rgb>0xffffff || b<a) return 0;
    if(a<0)a=0;
    if(b>W)b=W;
    if(a<b) {
        if(glow && job->dst==pixels)mark_span((int)y,(int)a,(int)b,(unsigned)rgb);
        uint32_t *dst=job->dst+y*W;
        for(int x=(int)a;x<(int)b;x++)dst[x]=(uint32_t)rgb;
    }
    return 1;
}
static int checked(zmh_result result,const char *name) {
    if(!result.error && result.value==1) return 1;
    fprintf(stderr,"%s: ZMath error %d at combined source line %d (expected return value 1)\n",
            name,result.error,result.line);
    return 0;
}
static void render_band(Band *j) {
    int lit=glow&&j->dst==pixels;
    if (lit) {
        if (j->stage==1){glow_square(j->begin,j->end);return;}
        if (j->stage==2){glow_combine(j->begin,j->end);return;}
        memset(possible+j->begin,0,(j->end-j->begin)*sizeof(wide));
    }
    zmi_racer_ports p={0};
    p.user=j;
    p.on_span=fill;
    /* Each public layer gets an independent checked instruction budget. */
    j->result=zmh_racer_world(&p,j->begin,j->end,snapshot());
    if(!j->result.error && j->result.value==1)
        j->result=zmh_racer_hud(&p,j->begin,j->end,snapshot());
    if(lit && !j->result.error && j->result.value==1)glow_trace(j->begin,j->end);
}
static int tick(int keys) {
    int64_t next[N];
    memcpy(next,state,sizeof next);
    zmi_racer_ports p={0};
    p.buf_put.data=next;
    p.buf_put.len=N;
    if(!checked(zmh_racer_advance_game(&p,snapshot(),keys),"advance_game"))return 0;
    memcpy(state,next,sizeof state);
    return 1;
}
static int replay_tick(void) {
    zmi_racer_ports p={0};
    zmh_result r=zmh_racer_demo_input(&p,snapshot());
    if(r.error || (uint64_t)r.value>511)return 0;
    return tick((int)r.value);
}
static void reset(int seed) {
    memset(state,0,sizeof state);
    state[7]=seed;
    state[17]=initial_view;
}

/* The main thread owns the upper band. The worker joins before the next tick.
 * Its only writable storage is its own row band. No app state is shared for
 * writing. Windows event hand-offs publish both inputs and results. */
#ifdef _WIN32
static Band lower;
static HANDLE ready,done,thread;
static int exit_worker;
static DWORD WINAPI worker(void *unused) {
    (void)unused;
    while(WaitForSingleObject(ready,INFINITE)==WAIT_OBJECT_0) {
        if(exit_worker)return 0;
        render_band(&lower);
        if(!SetEvent(done))return 1;
    }
    return 1;
}
static int begin_worker(void) {
    ready=CreateEventW(NULL,FALSE,FALSE,NULL);
    done=CreateEventW(NULL,FALSE,FALSE,NULL);
    if(ready && done)thread=CreateThread(NULL,0,worker,NULL,0,NULL);
    if(!thread) {
        if(ready)CloseHandle(ready);
        if(done)CloseHandle(done);
        return 0;
    }
    return 1;
}
static void end_worker(void) {
    if(!thread)return;
    exit_worker=1;
    SetEvent(ready);
    WaitForSingleObject(thread,INFINITE);
    CloseHandle(thread);
    CloseHandle(done);
    CloseHandle(ready);
    thread=NULL;
}
#endif
static int draw(void) {
#ifdef _WIN32
    if(thread) {
        zmi_racer_ports p={0};
        zmh_result split=zmh_racer_row_split(&p,snapshot());
        if(split.error || split.value<=0 || split.value>=H) {
            fprintf(stderr,"row_split must return a row from 1 to %d (ZMath error %d at line %d)\n",
                H-1,split.error,split.line);
            return 0;
        }
        int row=(int)split.value;
        Band upper={0,row,pixels,{0},0};
        lower=(Band){row,H,pixels,{0},0};
        HANDLE events[2]={done,thread};
        /* Join between passes so both sides of a seam see current data. */
        for(int stage=0;stage<(glow?3:1);stage++){
            upper.stage=lower.stage=stage;
            if(!SetEvent(ready))return 0;
            render_band(&upper);
            if(WaitForMultipleObjects(2,events,FALSE,INFINITE)!=WAIT_OBJECT_0)return 0;
            if(!checked(upper.result,"upper draw_band")||!checked(lower.result,"lower draw_band"))return 0;
        }
        return 1;
    }
#endif
    Band full={0,H,pixels,{0},0};
    for(full.stage=0;full.stage<(glow?3:1);full.stage++){
        render_band(&full);
        if(!checked(full.result,"single draw_band"))return 0;
    }
    return 1;
}

/* The test renders the same frame in independent partitions, with different
 * sentinels. A missed pixel or a worker drawing outside its band fails. */
static int check_frame(void) {
    memset(pixels,0xaa,sizeof pixels);
    memset(reference,0x55,sizeof reference);
    if(!draw())return 0;
    for(int y=0;y<H;y+=43) {
        Band j={y,y+43<H?y+43:H,reference,{0},0};
        render_band(&j);
        if(!checked(j.result,"reference strip"))return 0;
    }
    if(glow && !glow_reference())return 0;
    for(int i=0;i<W*H;i++){
        if(pixels[i]!=reference[i] || pixels[i]>0xffffff) {
            fprintf(stderr,"Band mismatch at x=%d y=%d mode=%lld tick=%lld\n",i%W,i/W,
                (long long)state[0],(long long)state[1]);
            return 0;
        }
    }
    return 1;
}
#define REQUIRE(c) do {if(!(c)){fprintf(stderr,"Check failed at host line %d: %s\n",__LINE__,#c);return 0;}}while(0)
static int self_check(void) {
    reset(0);
    Band clip={1,2,reference,{0},0};
    REQUIRE(!fill(&clip,0,0,1,0));
    REQUIRE(!fill(&clip,2,0,1,0));
    REQUIRE(!fill(&clip,1,3,1,0));
    REQUIRE(!fill(&clip,1,0,1,0x1000000));
    REQUIRE(fill(&clip,1,INT64_MIN,INT64_MAX,0x13579b));
    REQUIRE(reference[W-1]==0 && reference[W]==0x13579b);
    REQUIRE(reference[2*W-1]==0x13579b && reference[2*W]==0);
    zmi_racer_ports ports={0};
    REQUIRE(zmh_racer_advance_game(&ports,(zmh_span){state,16},0).error==ZMH_ASSERT);
    REQUIRE(zmh_racer_row_split(&ports,snapshot()).value==(initial_view?180:165));
    REQUIRE(check_frame());
    REQUIRE(tick(32)&&state[17]==!initial_view&&check_frame());
    REQUIRE(tick(32)&&state[17]==initial_view&&check_frame());
    REQUIRE(tick(4)&&state[0]==1);
    REQUIRE(tick(1)&&state[9]==-650);
    REQUIRE(tick(16)&&state[0]==2);
    REQUIRE(check_frame());
    int64_t paused=state[2];
    REQUIRE(tick(2)&&state[2]==paused);
    REQUIRE(tick(4)&&state[0]==1);
    REQUIRE(tick(8)&&state[2]==0&&state[6]==3);
    for(int n=1;n<4100&&state[0]==1;n++)REQUIRE(tick(0));
    REQUIRE(state[0]==3&&state[6]==0&&check_frame());
    REQUIRE(tick(4)&&state[7]==11);
    for(int seed=0;seed<32;seed++) {
        reset(seed);
        state[17]=seed&1;
        REQUIRE(replay_tick());
        for(int step=1;step<4100 && state[0]==1;step++) {
            REQUIRE(replay_tick());
            if(seed<3 && step%191==1)REQUIRE(check_frame());
        }
        REQUIRE(state[0]==4&&state[2]==48000&&state[12]==24&&state[6]==3&&state[5]==5490);
    }
    REQUIRE(check_frame());
    REQUIRE(tick(32)&&state[0]==4&&check_frame());
    printf("PASS 32 courses, 24 pickups each, pause, restart, crash, finish and 2D/3D switching and pixel-identical row partitions.\n");
    return 1;
}
static int number(const char *s,int limit) {
    int n=0;
    if(!*s)return -1;
    for(;*s;s++) {
        if(*s<'0'||*s>'9')return -1;
        n=10*n+*s-'0';
        if(n>limit)return -1;
    }
    return n;
}
static int write_frame(const char *name,int steps,int seed) {
    if(steps<0||seed<0)return 0;
    reset(seed);
    for(int n=0;n<steps;n++)if(!replay_tick())return 0;
    if(!draw())return 0;
    /* C11 exclusive creation prevents overwriting a saved frame. */
#ifdef _WIN32
    int fd=_open(name,_O_WRONLY|_O_BINARY|_O_CREAT|_O_EXCL,_S_IREAD|_S_IWRITE);
    FILE *f=fd<0?NULL:_fdopen(fd,"wb");
    if(!f&&fd>=0)_close(fd);
#else
    FILE *f=fopen(name,"wbx");
#endif
    if(!f){perror("create a new frame file");return 0;}
    int ok=fprintf(f,"P6\n%d %d\n255\n",W,H)>0;
    for(int y=0;ok && y<H;y++) {
        unsigned char row[3*W];
        for(int x=0;x<W;x++) {
            unsigned val=pixels[y*W+x];
            row[x*3]=(unsigned char)(val>>16);
            row[x*3+1]=(unsigned char)(val>>8);
            row[x*3+2]=(unsigned char)val;
        }
        ok=fwrite(row,1,sizeof row,f)==sizeof row;
    }
    if(fclose(f)!=0)ok=0;
    if(ok)printf("640x360 frame step=%d seed=%d distance=%lld points=%lld\n",
                 steps,seed,(long long)state[2],(long long)state[5]);
    return ok;
}

#ifdef _WIN32
static int held,edges,quit,refresh;
static BITMAPINFO info;
static int present(HDC dc,int w,int h) {
    if(w<=0||h<=0)return 1;
    int width=w,height=h;
    if((int64_t)w*H>(int64_t)h*W)width=h*W/H; else height=w*H/W;
    if(!width||!height)return 1;
    int x=(w-width)/2,y=(h-height)/2;
    if(width!=w||height!=h) {
        PatBlt(dc,0,0,w,y,BLACKNESS);
        PatBlt(dc,0,y+height,w,h-y-height,BLACKNESS);
        PatBlt(dc,0,y,x,height,BLACKNESS);
        PatBlt(dc,x+width,y,w-x-width,height,BLACKNESS);
    }
    SetStretchBltMode(dc,COLORONCOLOR);
    int n=StretchDIBits(dc,x,y,width,height,0,0,W,H,pixels,&info,DIB_RGB_COLORS,SRCCOPY);
    return n>0;
}
static int buttons(int mask) {
    return (mask&3)|((mask>>2)&3)|((mask&48)?64:0)|((mask&192)?128:0)|(mask&256);
}
static void key(UINT code,int down,int repeat) {
    int bit=0;
    if(code==VK_LEFT)bit=1;
    if(code==VK_RIGHT)bit=2;
    if(code=='A')bit=4;
    if(code=='D')bit=8;
    if(code=='W')bit=16;
    if(code==VK_UP)bit=32;
    if(code=='S')bit=64;
    if(code==VK_DOWN)bit=128;
    if(code=='Z')bit=256;
    if(down)held|=bit;else held&=~bit;
    if(!down||repeat)return;
    /* A press and release between timer ticks still counts as one tick. */
    edges|=buttons(bit);
    if(code==VK_SPACE)edges|=4;
    if(code=='R')edges|=8;
    if(code==VK_TAB)edges|=32;
    if(code==VK_ESCAPE)quit=1;
}
static int input(void) {
    int v=edges;
    edges=0;
    return v|buttons(held);
}
static LRESULT CALLBACK messages(HWND hwnd,UINT msg,WPARAM w,LPARAM l) {
    switch(msg) {
    case WM_KEYDOWN: case WM_KEYUP:
        key((UINT)w,msg==WM_KEYDOWN,(l>>30)&1);return 0;
    case WM_SETFOCUS: case WM_SIZE:
        refresh=1;return 0;
    case WM_KILLFOCUS:
        held=0;edges=16;return 0;
    case WM_ERASEBKGND:return 1;
    case WM_PAINT:{
        PAINTSTRUCT ps;
        RECT r;
        HDC dc=BeginPaint(hwnd,&ps);
        GetClientRect(hwnd,&r);
        if(!present(dc,r.right,r.bottom))quit=2;
        EndPaint(hwnd,&ps);
        return 0;
    }
    case WM_CLOSE:quit=1;return 0;
    case WM_DESTROY:PostQuitMessage(0);return 0;
    }
    return DefWindowProcW(hwnd,msg,w,l);
}
/* Exercise the real window procedure and blit on a hidden, non-activating
 * window and a memory DC. No global input, desktop capture or focus changes. */
static int window_test(HWND window) {
    REQUIRE(!IsWindowVisible(window));
    messages(window,WM_KEYDOWN,VK_SPACE,0);
    REQUIRE(tick(input())&&state[0]==1);
    messages(window,WM_KEYDOWN,VK_SPACE,(LPARAM)1<<30);
    REQUIRE(input()==0);
    messages(window,WM_KEYDOWN,VK_TAB,0);
    REQUIRE(tick(input())&&state[17]==!initial_view);
    messages(window,WM_KEYDOWN,VK_TAB,(LPARAM)1<<30);
    REQUIRE(input()==0);
    messages(window,WM_KEYDOWN,VK_UP,0);
    messages(window,WM_KEYDOWN,'Z',0);
    REQUIRE(input()==(64|256));
    messages(window,WM_KEYUP,VK_UP,0);
    messages(window,WM_KEYUP,'Z',0);
    REQUIRE(input()==0);
    messages(window,WM_KEYDOWN,VK_LEFT,0);
    messages(window,WM_KEYUP,VK_LEFT,0);
    REQUIRE(input()==1 && input()==0);
    messages(window,WM_KEYDOWN,'D',0);
    REQUIRE(tick(input())&&state[9]==650);
    messages(window,WM_KILLFOCUS,0,0);
    REQUIRE(tick(input())&&state[0]==2&&input()==0);
    REQUIRE(draw());
    HDC dc=CreateCompatibleDC(NULL);
    if(!dc)return 0;
    void *copy=NULL;
    HBITMAP bmp=CreateDIBSection(dc,&info,DIB_RGB_COLORS,&copy,NULL,0);
    if(!bmp){DeleteDC(dc);return 0;}
    HGDIOBJ previous=SelectObject(dc,bmp);
    int ok=present(dc,W,H)&&GdiFlush()&&copy!=NULL;
    for(int i=0;ok&&i<W*H;i++) {
        if((((uint32_t*)copy)[i]&0xffffff)!=pixels[i])ok=0;
    }
    /* A non-16:9 surface must have black side margins after resizing. */
    if(ok)ok=present(dc,W,H-40)&&GdiFlush()&&
        (((uint32_t*)copy)[10*W+3]&0xffffff)==0&&
        (((uint32_t*)copy)[10*W+W-4]&0xffffff)==0;
    SelectObject(dc,previous);
    DeleteObject(bmp);
    DeleteDC(dc);
    REQUIRE(ok && !IsWindowVisible(window));
    puts("PASS hidden window, keyboard, focus pause and all 230400 GDI pixels.");
    return 1;
}
/* Use the loaded executable name, never a command-line value or source
 * substitution. Limit the UTF-16 display name, preserve surrogate pairs,
 * suppress control and directional formatting, never expose a folder. */
enum { MAX_CAPTION=112 };
static void window_caption(wchar_t title[MAX_CAPTION]) {
    static const wchar_t suffix[]=L"  \x2022  ZMath Code";
    wchar_t path[32768];
    DWORD n=GetModuleFileNameW(NULL,path,32768);
    int used=0;
    if(n>0 && n<32768) {
        const wchar_t *base=path;
        for(DWORD i=0;i<n;i++) {
            if(path[i]==L'\\'||path[i]==L'/')base=path+i+1;
        }
        const wchar_t *end=path+n;
        if(end-base>=4 && !_wcsicmp(end-4,L".exe"))end-=4;
        while(base<end && used<80) {
            wchar_t c=*base++;
            if(c>=0xd800 && c<=0xdbff && base<end && *base>=0xdc00 && *base<=0xdfff) {
                if(used>78)break;
                title[used++]=c;
                title[used++]=*base++;
                continue;
            }
            if(c<32 || (c>=127 && c<160) || c==0x061c || (c>=0x200b && c<=0x200f)
                || (c>=0x2028 && c<=0x202e) || (c>=0x2060 && c<=0x206f)
                || (c>=0xd800 && c<=0xdfff) || c==0xfeff)c=L' ';
            if(c!=L' '||(used && title[used-1]!=L' '))title[used++]=c;
        }
    }
    if(used && title[used-1]==L' ')used--;
    title[used]=0;
    if(!used)wcscpy(title,L"Game");
    if(!_wcsicmp(title,L"Aster"))wcscpy(title,L"Aster Run");
    _Static_assert(80 + sizeof(suffix)/sizeof(suffix[0]) <= MAX_CAPTION,"caption buffer");
    wcscat(title,suffix);
}
static int caption_test(HWND hwnd,const wchar_t *expected) {
    wchar_t text[MAX_CAPTION];
    char encoded[MAX_CAPTION*4];
    if(IsWindowVisible(hwnd)||!GetWindowTextW(hwnd,text,MAX_CAPTION)||wcscmp(text,expected))return 0;
    if(!WideCharToMultiByte(CP_UTF8,WC_ERR_INVALID_CHARS,text,-1,encoded,sizeof(encoded),NULL,NULL))return 0;
    return puts(encoded)>=0;
}
static int window(int hidden) {
    SetProcessDPIAware();
    WNDCLASSW wc={0};
    wc.hInstance=GetModuleHandleW(NULL);
    wc.lpfnWndProc=messages;
    wc.lpszClassName=L"ZMathRacer";
    wc.hCursor=LoadCursorW(NULL,MAKEINTRESOURCEW(32512));
    if(!RegisterClassW(&wc))return 0;
    info.bmiHeader.biSize=sizeof(BITMAPINFOHEADER);
    info.bmiHeader.biWidth=W;
    info.bmiHeader.biHeight=-H;
    info.bmiHeader.biPlanes=1;
    info.bmiHeader.biBitCount=32;
    info.bmiHeader.biCompression=BI_RGB;
    reset(0);
    if(!draw())return 0;
    int zoom=!hidden && GetSystemMetrics(SM_CXSCREEN)>=1320 && GetSystemMetrics(SM_CYSCREEN)>=816?2:1;
    RECT area={0,0,zoom*W,zoom*H};
    DWORD style=WS_OVERLAPPEDWINDOW;
    AdjustWindowRect(&area,style,FALSE);
    wchar_t caption[MAX_CAPTION];
    window_caption(caption);
    HWND hwnd=CreateWindowExW(hidden?WS_EX_NOACTIVATE:0,wc.lpszClassName,caption,
        style,CW_USEDEFAULT,CW_USEDEFAULT,area.right-area.left,area.bottom-area.top,NULL,NULL,wc.hInstance,NULL);
    if(!hwnd)return 0;
    if(hidden) {
        int ok=caption_test(hwnd,caption) && (hidden==2 || window_test(hwnd));
        DestroyWindow(hwnd);
        return ok;
    }
    ShowWindow(hwnd,SW_SHOW);
    UpdateWindow(hwnd);
    /* No global timer-period changes. An optional process-local timer wakes
     * the loop at a tick boundary or on input, whichever happens first. */
    HANDLE timer=NULL;
#ifdef CREATE_WAITABLE_TIMER_HIGH_RESOLUTION
    timer=CreateWaitableTimerExW(NULL,NULL,CREATE_WAITABLE_TIMER_HIGH_RESOLUTION,
                                 TIMER_MODIFY_STATE|SYNCHRONIZE);
#endif
    LARGE_INTEGER freq,last,now;
    QueryPerformanceFrequency(&freq);
    QueryPerformanceCounter(&last);
    int64_t due=0;
    while(!quit) {
        MSG event;
        while(PeekMessageW(&event,NULL,0,0,PM_REMOVE)) {
            if(event.message==WM_QUIT){quit=1;break;}
            TranslateMessage(&event);
            DispatchMessageW(&event);
        }
        if(quit)break;
        QueryPerformanceCounter(&now);
        due+=(now.QuadPart-last.QuadPart)*HZ;
        last=now;
        if(due>8*freq.QuadPart)due=8*freq.QuadPart;
        int changed=refresh;
        refresh=0;
        while(due>=freq.QuadPart) {
            int keys=input();
            if(state[0]<=1||keys)changed=1;
            if(!tick(keys)){quit=2;break;}
            due-=freq.QuadPart;
        }
        if(quit)break;
        if(changed&&!IsIconic(hwnd)) {
            if(!draw()){quit=2;break;}
            InvalidateRect(hwnd,NULL,FALSE);
            UpdateWindow(hwnd);
        }
        if(quit)break;
        if(!edges && (state[0]>=2 || IsIconic(hwnd))) {
            /* Paused scenes consume no polling loop. Never replay the time
             * spent minimized or waiting for a new course. */
            MsgWaitForMultipleObjectsEx(0,NULL,INFINITE,QS_ALLINPUT,MWMO_INPUTAVAILABLE);
            QueryPerformanceCounter(&last);
            due=freq.QuadPart;
            continue;
        }
        QueryPerformanceCounter(&now);
        int64_t remaining=freq.QuadPart-due-(now.QuadPart-last.QuadPart)*HZ;
        if(remaining>0) {
            LARGE_INTEGER deadline;
            deadline.QuadPart=-(1+remaining*10000000/freq.QuadPart/HZ);
            if(timer && SetWaitableTimer(timer,&deadline,0,NULL,NULL,FALSE)) {
                MsgWaitForMultipleObjectsEx(1,&timer,INFINITE,QS_ALLINPUT,MWMO_INPUTAVAILABLE);
            } else {
                DWORD ms=(DWORD)(remaining*1000/freq.QuadPart/HZ);
                MsgWaitForMultipleObjectsEx(0,NULL,ms>0?ms:1,QS_ALLINPUT,MWMO_INPUTAVAILABLE);
            }
        }
    }
    if(timer)CloseHandle(timer);
    DestroyWindow(hwnd);
    return quit==1;
}
#endif

int main(int argc,char **argv) {
    int serial=0;
    while(argc>1) {
        if(!strcmp(argv[1],"--single")&&!serial)serial=1;
        else if(!strcmp(argv[1],"--glow")&&!glow)glow=1;
        else if(!strcmp(argv[1],"--top")&&!initial_view)initial_view=1;
        else break;
        argv++;argc--;
    }
    int ok=0;
#ifdef _WIN32
    if(!serial&&!begin_worker()) {
        fputs("Could not start second worker. Using one.\n",stderr);
    }
    if(argc==1)ok=window(0);
    else if(argc==2&&!strcmp(argv[1],"--window-check"))ok=window(1);
    else if(argc==2&&!strcmp(argv[1],"--caption-check"))ok=window(2);
    else
#endif
    if(argc==2&&!strcmp(argv[1],"--check"))ok=self_check();
    else if(argc>=3&&argc<=5&&!strcmp(argv[1],"--frame")) {
        ok=write_frame(argv[2],argc>=4?number(argv[3],4100):0,argc==5?number(argv[4],31):0);
    } else {
        fputs("Usage: racer [--single] [--top] [--glow] [--check | --frame NEW.ppm [step 0..4100 [seed 0..31]]]\n"
              "On Windows run without options to play. Use --caption-check or --window-check for hidden tests.\n",stderr);
    }
#ifdef _WIN32
    end_worker();
#endif
    return ok?0:1;
}
