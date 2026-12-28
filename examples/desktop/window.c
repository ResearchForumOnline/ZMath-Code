/* Win32 adapter for the ZMath desktop example. No file, network or device
 * permissions beyond the drawing window and two system counters. */
#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <windowsx.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include "panel.h"
#include "weights.h"

enum { WIDTH=856, HEIGHT=586 };
static const COLORREF paper=RGB(17,25,35), white=RGB(241,246,250);
static const COLORREF mint=RGB(77,232,197), quiet=RGB(163,183,202);
typedef struct {
    int64_t pixels[64], answer;
    HDC canvas;
    int brush, last_x, last_y;
    int failed;
} App;

static int ink(void *state, int64_t index, int64_t *out) {
    if ((uint64_t)index>=64) return 0;
    *out=((App *)state)->pixels[index];
    return 1;
}
static int put(void *state, int64_t index, int64_t level, int64_t *out) {
    if ((uint64_t)index>=64 || (uint64_t)level>16) return 0;
    ((App *)state)->pixels[index]=level;
    *out=1;
    return 1;
}
static int device(void *state, int64_t which, int64_t *out) {
    (void)state;
    if(which==0) {
        SYSTEM_INFO info;
        GetNativeSystemInfo(&info);
        *out=info.dwNumberOfProcessors;
    } else if(which==1) {
        MEMORYSTATUSEX info={0};
        info.dwLength=sizeof(info);
        *out=GlobalMemoryStatusEx(&info) ? (int64_t)(info.ullAvailPhys>>20) : -1;
    } else return 0;
    return 1;
}
static void box(HDC dc, RECT area, COLORREF color, int radius) {
    HBRUSH brush=CreateSolidBrush(color);
    HGDIOBJ old=SelectObject(dc,brush);
    HGDIOBJ stroke=SelectObject(dc,GetStockObject(NULL_PEN));
    RoundRect(dc,area.left,area.top,area.right,area.bottom,radius,radius);
    SelectObject(dc,stroke);
    SelectObject(dc,old);
    DeleteObject(brush);
}
static void label(HDC dc, RECT area, const wchar_t *text, int size, int weight,
                  COLORREF color, int center) {
    HFONT font=CreateFontW(-size,0,0,0,weight,0,0,0,DEFAULT_CHARSET,OUT_DEFAULT_PRECIS,
                           CLIP_DEFAULT_PRECIS,CLEARTYPE_QUALITY,DEFAULT_PITCH,L"Segoe UI");
    HGDIOBJ old=SelectObject(dc,font);
    SetTextColor(dc,color);
    SetBkMode(dc,TRANSPARENT);
    DrawTextW(dc,text,-1,&area,DT_SINGLELINE|DT_VCENTER|DT_NOPREFIX|(center?DT_CENTER:DT_LEFT));
    SelectObject(dc,old);
    DeleteObject(font);
}
static int draw(void *state,int64_t kind,int64_t x,int64_t y,int64_t w,int64_t h,
                int64_t value,int64_t *out) {
    HDC dc=((App *)state)->canvas;
    if(!dc || (uint64_t)x>WIDTH || (uint64_t)y>HEIGHT || w<=0 || h<=0 ||
       w>WIDTH-x || h>HEIGHT-y) return 0;
    RECT area={(LONG)x,(LONG)y,(LONG)(x+w),(LONG)(y+h)};
    wchar_t text[64]={0};
    switch(kind) {
    case 0: FillRect(dc,&area,GetStockObject(BLACK_BRUSH)); box(dc,area,paper,0); break;
    case 1:
        label(dc,area,L"Z M A T H    /    V 1 4     +     L O C A L   I N F E R E N C E",14,700,mint,0);
        area.left=688; box(dc,area,RGB(26,64,64),28);
        label(dc,area,L"CPU   /   Offline",14,600,mint,1); break;
    case 2: label(dc,area,L"Draw a digit",33,650,white,0); break;
    case 3: box(dc,area,RGB(26,42,55),28); break;
    case 4: label(dc,area,L"MODEL PREDICTION",15,650,quiet,0); break;
    case 5:
        if(value < -1 || value>9) return 0;
        text[0]=value==-1 ? L'\x2014' : (wchar_t)(L'0'+value);
        label(dc,area,text,112,650,mint,0); break;
    case 6: label(dc,area,value==-1 ? L"Draw to see a prediction." : L"Nearest of 80 learned patterns",17,400,white,0); break;
    case 7: case 8:
        box(dc,area,RGB(24,35,48),12); area.left+=19;
        label(dc,area,kind==7 ? L"Logical processors" : L"Available RAM",17,450,quiet,0);
        area.left=665; area.right-=6;
        if(value<0) wcscpy(text,L"Unavailable");
        else if(kind==7) swprintf(text,64,L"%lld",(long long)value);
        else swprintf(text,64,L"%.1f GiB",(double)value/1024.0);
        label(dc,area,text,20,600,white,1); break;
    case 9: label(dc,area,L"Right-click to erase. Shift adds light ink.",16,400,quiet,0); break;
    case 10: case 11:
        box(dc,area,kind==10 ? mint : RGB(41,57,73),14);
        label(dc,area,kind==10 ? L"Clear   (C)" : L"Example   (E)",16,600,kind==10 ? paper : white,1); break;
    case 12: box(dc,area,value==0 ? RGB(36,51,66) : value==16 ? mint : RGB(66,137,135),11); break;
    default: return 0;
    }
    *out=1;
    return 1;
}

static zmi_panel_ports ports(App *s) {
    zmi_panel_ports p={s,ink,put,device,draw};
    return p;
}
static void update(HWND wnd,App *s,zmh_result change) {
    if(change.error) s->failed=1;
    if(change.value) {
        zmi_panel_ports p=ports(s);
        zmh_span weights={digit_centers,5120};
        zmh_result r=zmh_panel_prediction(&p,weights);
        s->failed=r.error; s->answer=r.error ? -1 : r.value;
    }
    InvalidateRect(wnd,NULL,FALSE);
}
static void render(App *s,HDC dc, int w,int h) {
    zmi_panel_ports p=ports(s);
    int saved=SaveDC(dc);
    SetMapMode(dc,MM_ANISOTROPIC);
    SetWindowExtEx(dc,WIDTH,HEIGHT,NULL);
    SetViewportExtEx(dc,w,h,NULL);
    s->canvas=dc;
    zmh_result z=zmh_panel_paint(&p,s->answer);
    s->canvas=NULL;
    if(z.error || s->failed) {
        RECT e={40,65,816,126};
        box(dc,e,paper,0);
        label(dc,e,L"Could not evaluate this drawing. Press C to clear it.",21,600,white,0);
    }
    RestoreDC(dc,saved);
}
static LRESULT CALLBACK handler(HWND wnd,UINT msg,WPARAM wp,LPARAM lp) {
    if(msg==WM_NCCREATE)
        SetWindowLongPtrW(wnd,GWLP_USERDATA,(LONG_PTR)((CREATESTRUCTW *)lp)->lpCreateParams);
    App *s=(App *)GetWindowLongPtrW(wnd,GWLP_USERDATA);
    if(!s) return DefWindowProcW(wnd,msg,wp,lp);
    zmi_panel_ports p=ports(s);
    RECT r;
    GetClientRect(wnd,&r);
    switch(msg) {
    case WM_CREATE:
        update(wnd,s,zmh_panel_reset(&p,1)); SetTimer(wnd,1,3000,NULL); return 0;
    case WM_TIMER: InvalidateRect(wnd,NULL,FALSE); return 0;
    case WM_KEYDOWN:
        if(wp=='C'||wp=='E') update(wnd,s,zmh_panel_reset(&p,wp=='E'));
        else if(wp==VK_ESCAPE) DestroyWindow(wnd);
        return 0;
    case WM_LBUTTONDOWN: case WM_RBUTTONDOWN: case WM_MOUSEMOVE: {
        if(r.right<=0 || r.bottom<=0) return 0;
        int x=MulDiv(GET_X_LPARAM(lp),WIDTH,r.right),y=MulDiv(GET_Y_LPARAM(lp),HEIGHT,r.bottom);
        if(msg!=WM_MOUSEMOVE) {
            s->brush=msg==WM_RBUTTONDOWN ? 2 : (wp&MK_SHIFT) ? 4 : 1;
            s->last_x=x; s->last_y=y;
            zmh_result hit=zmh_panel_cell(&p,x,y);
            if(!hit.error && hit.value>=0) SetCapture(wnd);
            update(wnd,s,zmh_panel_pointer(&p,x,y,s->brush));
        } else if(s->brush && GetCapture()==wnd) {
            int dx=x-s->last_x,dy=y-s->last_y;
            int n=1+(abs(dx)+abs(dy))/15;
            if(n>128) n=128;
            zmh_result change={0,0,0,0};
            for(int i=1;i<=n;++i) {
                zmh_result q=zmh_panel_pointer(&p,s->last_x+MulDiv(dx,i,n),s->last_y+MulDiv(dy,i,n),s->brush==1?3:s->brush);
                change.value|=q.value; change.error|=q.error;
            }
            if(change.value || change.error) update(wnd,s,change);
            s->last_x=x; s->last_y=y;
        }
        return 0;
    }
    case WM_LBUTTONUP: case WM_RBUTTONUP:
        if(GetCapture()==wnd) ReleaseCapture();
        s->brush=0; return 0;
    case WM_CAPTURECHANGED: s->brush=0; return 0;
    case WM_GETMINMAXINFO: ((MINMAXINFO *)lp)->ptMinTrackSize.x=656;
        ((MINMAXINFO *)lp)->ptMinTrackSize.y=478; return 0;
    case WM_PAINT: {
        PAINTSTRUCT ps;
        HDC target=BeginPaint(wnd,&ps);
        if(r.right>0 && r.bottom>0) {
            HDC dc=CreateCompatibleDC(target);
            HBITMAP frame=CreateCompatibleBitmap(target,r.right,r.bottom);
            if(dc && frame) {
                HGDIOBJ old=SelectObject(dc,frame);
                render(s,dc,r.right,r.bottom);
                BitBlt(target,0,0,r.right,r.bottom,dc,0,0,SRCCOPY);
                SelectObject(dc,old);
            } else render(s,target,r.right,r.bottom);
            if(frame) DeleteObject(frame);
            if(dc) DeleteDC(dc);
        }
        EndPaint(wnd,&ps); return 0;
    }
    case WM_DESTROY: KillTimer(wnd,1); PostQuitMessage(0); return 0;
    }
    return DefWindowProcW(wnd,msg,wp,lp);
}

int WINAPI WinMain(HINSTANCE inst,HINSTANCE prev,LPSTR line,int show) {
    (void)prev;
    SetProcessDPIAware();
    WNDCLASSW wc={0};
    wc.hInstance=inst; wc.lpfnWndProc=handler; wc.lpszClassName=L"ZMathV14Desk";
    wc.hCursor=LoadCursorW(NULL,MAKEINTRESOURCEW(32512));
    wc.style=CS_HREDRAW|CS_VREDRAW;
    if(!RegisterClassW(&wc)) return 1;
    App s={0};
    RECT client={0,0,WIDTH,HEIGHT};
    AdjustWindowRect(&client,WS_OVERLAPPEDWINDOW,0);
    HWND win=CreateWindowW(wc.lpszClassName,L"ZMath Code  /  V14 digit lab",WS_OVERLAPPEDWINDOW,
        CW_USEDEFAULT,CW_USEDEFAULT,client.right-client.left,client.bottom-client.top,
        NULL,NULL,inst,&s);
    if(!win) return 2;
    if(!strcmp(line,"--self-test")) {
        const int initial=(int)s.answer;
        SendMessageW(win,WM_KEYDOWN,'C',0);
        if(s.failed || initial!=0 || s.answer!=-1) return 3;
        SendMessageW(win,WM_LBUTTONDOWN,MK_LBUTTON,MAKELPARAM(50,145));
        SendMessageW(win,WM_LBUTTONUP,0,MAKELPARAM(50,145));
        if(s.failed || s.pixels[0]!=16 || s.answer<0) return 4;
        SendMessageW(win,WM_RBUTTONDOWN,MK_RBUTTON,MAKELPARAM(50,145));
        SendMessageW(win,WM_RBUTTONUP,0,MAKELPARAM(50,145));
        if(s.failed || s.pixels[0] || s.answer!=-1) return 5;
        SendMessageW(win,WM_KEYDOWN,'E',0);
        int64_t cpu=0,ram=0;
        int ok=!s.failed && s.answer==0 && device(&s,0,&cpu) && cpu>0 && device(&s,1,&ram) && ram>0;
        DestroyWindow(win);
        return ok?0:6;
    }
    ShowWindow(win,show);
    UpdateWindow(win);
    MSG m;
    BOOL status;
    while((status=GetMessageW(&m,NULL,0,0))>0) {TranslateMessage(&m); DispatchMessageW(&m);}
    return status<0 ? 7 : (int)m.wParam;
}
