# Looply Desktop

Looply'nin Windows masaüstü uygulaması. **Wails v2** (Go arka uç) ve derleme adımı
gerektirmeyen vanilla JavaScript arayüzden oluşur.

- **Sürüm:** 0.2.6
- **Web sitesi:** https://looplybeta.gt.tc
- **Teknoloji:** Go 1.26, Wails v2.17.3, WebView2, saf JS/CSS

## Dizin yapısı

```
Looply Desktop/
├─ Looply/                       # Uygulamanın kaynak kodu
│  ├─ main.go                    # Wails uygulama girişi (frontend/dist gömülür)
│  ├─ app.go                     # Ön yüze açılan App metotları
│  ├─ internal/
│  │  ├─ ytm/                    # YouTube Music istemcisi (arama, albüm, çalma listesi)
│  │  ├─ stream/                 # yt-dlp ile ses akışı çözümleme
│  │  ├─ lyrics/                 # LRCLIB söz istemcisi
│  │  └─ store/                  # Ayar/kitaplık kalıcılığı (%AppData%\Looply\settings.json)
│  ├─ frontend/dist/             # Arayüz kaynağı (index.html, js/app.js, css/, fonts/, img/)
│  ├─ frontend/src/              # Wails şablonundan kalan örnek dosyalar
│  ├─ build/                     # Wails derleme varlıkları (ikon, manifest, NSIS installer)
│  ├─ wails.json                 # Wails proje yapılandırması
│  └─ go.mod / go.sum
├─ fetch_icons.cjs               # dist/js/icons.js içindeki Material ikonlarını yeniler
├─ .gitignore
└─ .gitattributes
```

## Gereksinimler

- Windows 10/11 (WebView2 çalışma zamanı)
- [Go 1.26+](https://go.dev/dl/)
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation) (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)

### yt-dlp.exe

`Looply/internal/stream/stream.go` dosyası yt-dlp ikilisini `//go:embed bin/yt-dlp.exe`
ile uygulamanın içine gömer. Bu üçüncü parti ikili (yaklaşık 23 MB) repoda **tutulmaz**.
Derlemeden önce bir kez indirilmelidir:

```
Looply/internal/stream/bin/yt-dlp.exe
```

İndirme adresi: https://github.com/yt-dlp/yt-dlp/releases (Windows `.exe` dosyası)

## Derleme

```powershell
cd Looply
wails build            # -> build/bin/Looply.exe
wails build -nsis      # -> build/bin/Looply-<sürüm>-amd64-installer.exe (Windows kurulum paketi)
wails dev              # canlı geliştirme
```

## Repoya dahil edilmeyenler

Aşağıdaki dosyalar `.gitignore` ile hariç tutulur:

| Hariç tutulan | Neden |
| --- | --- |
| `Looply.exe`, `Looply-amd64-installer.exe`, `Looply/build/bin/`, `Looply/build/windows/installer/tmp/` | Derleme çıktıları (ikili dosyalar) |
| `Looply/internal/stream/bin/yt-dlp.exe` | Üçüncü parti ikili; derlemeden önce indirilir |
| `home.html`, `auth.js`, `enhance.js` | Eski web prototipi; `home.html` içinde gömülü API anahtarları var |
| `.env*`, `*.key`, `*.pem`, `*.log`, `secrets.*` | Yerel sırlar / ortam dosyaları |
