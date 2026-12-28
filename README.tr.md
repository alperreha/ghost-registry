# Ghost Registry

[English](README.md) · [CLI indir](https://github.com/alperreha/ghost-registry/releases/latest) · [Özel alan adı](docs/domain.md)

Laptopundaki bir Docker imajını, bir bulut registry’sine yüklemeden başka bir Docker sunucusundan çek. Laptopun dışarıya port açmasına veya Ghost sunucusuna Docker soketini vermesine gerek yok.

```text
Hedef VM                                Fly.io                      Laptop
docker pull  ───── HTTPS ─────▶  Go /v2/ aktarıcısı  ◀──── WSS ───── ghost connect
                                      │                                │
                              Fiber API + React                 Docker CLI + yerel
                              Cloud Firestore                   geçici registry
```

Bağlantıyı laptop başlatır. Her registry isteği, açık tünelde ayrı bir HTTP akışı üzerinden yerel CLI’a gider. Sunucu imaj katmanlarını diske yazmaz. İmaj içeriği ve istekler sunucudan geçtiği için sunucuya güvenmen gerekir. TLS her iki ağ bağlantısını korur. [Fly makinesi, kalıcı disk ve veri çıkışı ücretli olabilir](https://fly.io/docs/about/pricing/).

## Dev ve prod kurulumu

[Firebase kurulum rehberi](FIREBASE.md) ile her ortamda ayrı Authentication, Cloud Firestore ve Google Analytics projesi bağla. Yerelde gerçek dev projesini kullanmak için `.env.dev` dosyasını doldur ve `make dev` çalıştır. Fly tarafında [dev](fly.dev.json) ve [prod](fly.json) yapılandırmaları ayrıdır. Kalıcı Fly diski gerekmiyor.

## Yerel deneme

Go 1.26.7+, Node.js 24.12+, npm, Make ve çalışan bir Docker Engine kullan. Komutları proje kökünde çalıştır.

```sh
make demo
```

[localhost:8080](http://localhost:8080) üzerinde **Go to application → Use local demo** ile giriş yap. Kullanıcı adını seç ve **Create connection** düğmesine bas. Bu modda yalnızca loopback dinlenir, tek demo kullanıcısı yöneticidir ve veritabanı bellektedir. Demo modunu dışarıya açma. Vite ile geliştirme için iki ayrı terminalde çalıştır.

```sh
GHOST_DEMO=1 go run ./cmd/server
```

```sh
npm --prefix web ci
npm --prefix web run dev
```

Vite panel isteklerini 8080’e iletir. CLI her zaman panelde görünen sunucu adresine bağlanır. Uzak bir makinedeki localhost o makineyi gösterir. İki ayrı bilgisayardan kullanım için aşağıdaki HTTPS kurulumunu yap. Docker Desktop’ın ayrı sanal makinesiyle uçtan uca yerel deneme için `make smoke` kullan.

## CLI nasıl çalıştırılır?

CLI yalnızca imajı paylaşan bilgisayarda çalışır. Hedef VM’de Docker yeterli. Aşağıdaki örnek **Apple Silicon Mac** içindir. Intel Mac için `ghost_darwin_amd64.tar.gz`, Linux için işlemcine göre `ghost_linux_amd64.tar.gz` veya `ghost_linux_arm64.tar.gz` kullan.

Terminalde boş bir klasör aç. Komutlar arşivi indirir, SHA-256 değerini doğrular, dosyayı çıkarır ve sürümü gösterir.

```sh
base=https://github.com/alperreha/ghost-registry/releases/latest/download
asset=ghost_darwin_arm64.tar.gz
wget "$base/$asset" "$base/SHA256SUMS" &&
  grep -F "  $asset" SHA256SUMS | shasum -a 256 -c - &&
  tar -xzf "$asset" ghost &&
  ./ghost --version
```

Mac’inde `wget` yoksa o satırı `curl -fSLO "$base/$asset" -fSLO "$base/SHA256SUMS" &&` ile değiştir. Linux’ta `shasum -a 256 -c -` yerine `sha256sum -c -` da kullanabilirsin.

**Arşivi zaten açtıysan** terminalde `ghost` dosyasının bulunduğu klasöre geçip `./ghost --version` çalıştır. Baştaki `./` mevcut klasörü belirtir. `ghost --version` komutu için dosyanın PATH içindeki bir dizinde olması gerekir. Windows’ta ZIP dosyasını `SHA256SUMS` ile doğrula, aç ve PowerShell’de `.\ghost.exe --version` çalıştır.

## İmaj paylaşımı

1. İmajı paylaşan bilgisayarda Docker’ı başlat ve terminalde CLI’ı çıkardığın klasöre geç. Kaynak koddan kurmayı tercih edersen `go install ./cmd/ghost` ile kurup Go bin dizinini PATH’e ekle ve aşağıda `./ghost` yerine `ghost` kullan.
2. Panelde Google veya GitHub ile oturum aç. Kullanıcı adın kalıcıdır. Örneğin `alper` seç. **Create connection** iki farklı anahtar üretir. Paneli yenilemeden Docker parolasını al.
3. Laptopta aşağıdaki komutu çalıştır ve istendiğinde **One-time CLI key** değerini yapıştır. Komut açık kalsın. Otomasyon için anahtarı standart girdiden de verebilirsin.

```sh
./ghost connect --server https://ghost-registry.yazgan.xyz --user alper
```

4. Laptopta ikinci bir terminal aç. Mevcut `alpine:v1` imajına yeni bir etiket ekle. Panelde **Check setup & list images** ile kontrol et.

```sh
docker tag alpine:v1 ghost-registry.yazgan.xyz/alper/alpine:v1
```

5. Hedef makinede **Docker password** değerini `login` sırasında gir. Bu komutları sunucu konsolundan, bir CI işinden veya makine başlangıç betiğinden çalıştırabilirsin. Ghost hedefte kendiliğinden komut yürütmez.

```sh
docker login ghost-registry.yazgan.xyz -u alper
docker pull ghost-registry.yazgan.xyz/alper/alpine:v1
docker logout ghost-registry.yazgan.xyz
```

6. **Revoke** veya CLI’da Ctrl+C ile oturumu bitir. Önceden hedefe indirilen kopyalar hedefte kalır. Parolayı kaybettiysen eski bağlantıyı iptal edip yenisini oluştur.

### Neler paylaşılır?

- Yalnızca `<registry>/<kullanıcı>/<repo>:<tag>` biçimindeki etiketler sunulur. İlk istekte CLI, etkin Docker context’inde `docker image inspect` ve `docker image save` çalıştırır. Katmanları ve manifestleri yerel geçici bir dizinde hazırlar. İlk istek büyük imajlarda yavaş olabilir. Laptopta arşiv ve katmanlar için boş yer bırak.
- `--list-all` diğer imaj etiketlerini de kendi paneline gönderir. Bu etiketlerden pull yapılamaz.
- `--allow-push` ile bağlanırsan aynı Docker parolasıyla kendi alanına `docker push` yapılabilir. Gelen imajlar yalnızca bu oturumun geçici registry’sinde kalır. Docker Engine’e yüklenmez veya çalıştırılmaz. Aynı etiketin yerel görünümünü oturum sonuna kadar gölgeleyebilir. Katman başına sınır 4 GiB. Toplam disk kotası yoktur. Bu seçeneği yalnızca güvendiğin istemciler için aç.
- İmaj önbelleği CLI normal kapandığında silinir. Tek etiketi kaldırmak daha önce sunulmuş bir digest’i iptal etmez. Erişimi kesmek için oturumu iptal et.
- Tek platformlu imajları hedefle. Örneğin Apple Silicon’dan x86-64 Linux tabanlı bir VM’ye göndermek için `docker buildx build --platform linux/amd64 --load -t alpine:v1 .` kullan. CLI mimari dönüşümü yapmaz. Birden çok platform içeren arşivlerin dışa aktarımı desteklenmez.

## Oturumlar ve erişim

Her hesap için bir bekleyen veya bağlı oturum olabilir. Varsayılan süre oluşturulduğundan itibaren 30 dakikadır. `CONNECTION_TTL` 1m ile 1h arasında ayarlanabilir. Anahtarların yalnızca SHA-256 özetleri Firestore’a yazılır. CLI anahtarı ilk bağlantıda tüketilir. Oturum sonunda tünel kapatılır. Ayrıntılar için [Firebase, yönetici ve Fly.io rehberine](FIREBASE.md) bak.

## Doğrulama

```sh
make test
make smoke
npm --prefix web run build
docker build -t ghost-registry:local .
```

`make test` yerel test anahtarıyla kimlik ve rol denetimini, tek oturum kuralını, TLS tünelini, iptal ve yükleme kontrollerini çalıştırır. `make smoke` geçici Docker ayarlarıyla gerçek login, pull, katman bütünlüğü, push, tekrar pull ve iptal sonrası erişim reddini sınar. Docker Desktop’ta 18081 ve 18082 portları için geçici bir yönlendirici kullanır. Test sonunda kendi imajlarını ve konteynerini kaldırır.
