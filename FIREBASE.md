# Ghost Registry için Firebase kurulumu

Önce **Ghost Registry Dev** ile adımları tamamla. Prod için ayrı bir Firebase projesi oluştur ve aynı adımları o projenin kendi değerleriyle tekrarla. Dev projesinin görünen adı ile **Project ID** farklı olabilir. Project ID’yi konsoldan kopyala.

| Ayar | Dev | Prod |
| --- | --- | --- |
| Firebase projesi | Ghost Registry Dev | Ghost Registry Prod |
| Yerel değişkenler | `.env.dev` | `.env.prod` |
| Fly yapılandırması | [fly.dev.json](fly.dev.json) | [fly.json](fly.json) |
| Önerilen Fly uygulaması | `ghost-registry-dev` | `ghost-registry` |
| Web adresi | `ghost-registry-dev.yazgan.xyz` | `ghost-registry.yazgan.xyz` |
| Analytics | Dev GA4 mülkü | Prod GA4 mülkü |
| Sunucu anahtar dosyası | `~/.config/ghost-registry/dev.json` | `~/.config/ghost-registry/prod.json` |

Fly isimleri örnektir. İsim değişirse ilgili JSON içinde `app` ve `PUBLIC_URL` değerlerini, Firebase yetkili alan adlarını ve GitHub uygulama ayarlarını güncelle. Bu proje web sayfasını ve Docker trafiğini Go/Fly.io üzerinden sunar. Hesaplar Firebase Auth’ta, kalıcı uygulama verileri Cloud Firestore’da, web kullanım ölçümleri Analytics’te tutulur. Hosting, Realtime Database, Storage ve Functions açmana gerek yok.

## 1. Uygulama ve Analytics

1. [Firebase Console](https://console.firebase.google.com/) içinde **Ghost Registry Dev** projesini aç. Sol üstteki dişli simgesinden **Project settings → Integrations → Google Analytics** sayfasına git. Bağlıysa mülkü kontrol et. Bağlı değilse **Enable** veya **Link** ile bir Analytics hesabı seç ve dev için ayrı GA4 mülkü oluştur.
2. **Project settings → General → Your apps → Add app → Web** bölümünde `</>` simgesini seç. Uygulama adı olarak `ghost-registry-web-dev` yaz. Firebase Hosting seçimini boş bırak. **Register app** ile devam et. SDK projeye ekli.
3. **SDK setup and configuration → Config** bölümünden aşağıdaki değerleri al. Web uygulaması Analytics’ten önce oluşturulduysa ayarları yenile. Ölçüm kimliğini gerekirse Google Analytics → Admin → Data streams → ilgili Web stream üzerinden kopyala.

| Firebase web config | Ortam değişkeni |
| --- | --- |
| `projectId` | `FIREBASE_PROJECT_ID` |
| `apiKey` | `FIREBASE_API_KEY` |
| `authDomain` | `FIREBASE_AUTH_DOMAIN` |
| `appId` | `FIREBASE_APP_ID` |
| `measurementId` | `FIREBASE_MEASUREMENT_ID` (G- ile başlar) |

`authDomain` için Firebase’in verdiği değeri kullan. `PUBLIC_URL` ayrı bir ayardır. `storageBucket` ve `messagingSenderId` gerekli değil. Web SDK ayarları tarayıcıya gönderilir. Service account özel anahtarını ve GitHub client secret değerini web config içine yazma.

[Web uygulaması kaydı](https://firebase.google.com/docs/web/setup) · [Analytics web kurulumu](https://firebase.google.com/docs/analytics/get-started?platform=web)

## 2. Google ve GitHub ile giriş

1. **Build → Authentication → Get started → Sign-in method → Add new provider → Google** yolunda sağlayıcıyı aç. Destek e-postanı seç ve kaydet.
2. Aynı ekranda **GitHub** sağlayıcısını seç. Firebase’in gösterdiği callback URL’yi aynen kopyala. Genellikle `https://<project-id>.firebaseapp.com/__/auth/handler` biçimindedir.
3. [GitHub → Developer settings → OAuth Apps → New OAuth App](https://github.com/settings/applications/new) ekranında dev için yeni uygulama oluştur. Homepage URL alanında dev web adresini, Authorization callback URL alanında Firebase’in gösterdiği adresi kullan. Client ID ve client secret değerlerini **Firebase’in GitHub sağlayıcısı ekranına** gir ve kaydet. Prod için callback farklıdır. Ayrı bir GitHub OAuth uygulaması oluştur.
4. **Authentication → Settings → Authorized domains** bölümünde dev için `localhost` ve `ghost-registry-dev.yazgan.xyz` ekle. Prod projesine `ghost-registry.yazgan.xyz` ekle. Bu kutuya protokol, port veya yol yazma. Firebase’in kendi alan adlarını koru.

[Google giriş rehberi](https://firebase.google.com/docs/auth/web/google-signin) · [GitHub giriş rehberi](https://firebase.google.com/docs/auth/web/github-auth)

## 3. Firestore

1. **Build → Firestore Database → Create database** yolunda **Standard edition**, **Native mode** (seçenek varsa) ve **(default)** veritabanını seç.
2. Fly için Frankfurt (`fra`) seçildi. Yakın bir [Firestore bölgesi](https://firebase.google.com/docs/firestore/locations) olarak `europe-west3` (Frankfurt) önerilir. Konum oluşturulduktan sonra değiştirilemez.
3. **Start in production mode** seç ve oluştur. **Rules** sekmesinde [firestore.rules](firestore.rules) ile aynı kuralların yayınlandığını doğrula. Varsayılan kurallar doğrudan istemci erişimini zaten reddediyorsa değişiklik gerekmez. Başka veri içeren bir projeye bu kuralları topluca uygulama.
4. Koleksiyonları veya index’leri elle açma. İlk kullanıcı adı seçiminde `users/{uid}` ve `usernames/{username}` oluşur. **Create connection** ile `connections/{username}` oluşur. İptalde bu belge silinir. Süresi geçmiş bir belge kalsa da erişim kapalıdır ve yeni oturum belgenin üzerine yazabilir.

Tarayıcı doğrudan Firestore’a yazmaz. Go API [Firebase ID token’ını doğrular](https://firebase.google.com/docs/auth/admin/verify-id-tokens) ve veriye [IAM](https://firebase.google.com/docs/firestore/security/iam) yetkisiyle erişir. Firestore kurallarını herkese açma. Sunucu birincil alan adını veya kullanıcı e-postasını Analytics ile eşleştirmez.

## 4. Go sunucusuna Firestore erişimi

[Google Cloud Console → IAM & Admin → Service Accounts](https://console.cloud.google.com/iam-admin/serviceaccounts) ekranında Firebase ile **aynı Project ID** seçili olmalı.

1. **Create service account** ile `ghost-registry-server-dev` oluştur. Yalnızca **Cloud Datastore User** (`roles/datastore.user`) rolünü ver. Owner, Editor ve Firebase Admin rollerine ihtiyaç yok.
2. Anahtar kullanarak kuracaksan **Keys → Add key → Create new key → JSON** ile dosyayı indir. Proje dizininin dışında sakla. Özel anahtarı chat’e, Git’e veya web arayüzüne koyma.
3. Dosyayı aşağıdaki örnekteki konuma taşı. İlk satırdaki dosya adını kendi indirdiğin dosyayla değiştir.

```sh
key="$HOME/Downloads/indirilen-dosya.json"
mkdir -p "$HOME/.config/ghost-registry"
mv -i "$key" "$HOME/.config/ghost-registry/dev.json"
chmod 600 "$HOME/.config/ghost-registry/dev.json"
```

Anahtar oluşturma kuruluş politikasıyla kapalıysa politikayı devre dışı bırakma. Yerelde `GOOGLE_APPLICATION_CREDENTIALS` satırını kaldırıp [Application Default Credentials](https://cloud.google.com/docs/authentication/provide-credentials-adc) ile yetkili bir hesap kullanabilirsin. Fly için bu rehber ayrı bir [service account anahtarı](https://cloud.google.com/iam/docs/keys-create-delete) kullandığını varsayar. Anahtarı düzenli yenile.

## 5. Dev projesini yerelde dene

Proje kökündeki [örnek dosyayı](.env.example) temel al. `.env.dev` yoksa `cp .env.example .env.dev` çalıştır. Dosyadaki beş Firebase alanını 1. adımdan doldur. İstersen Analytics kurulana kadar `FIREBASE_MEASUREMENT_ID=` satırını boş bırak. `APP_ENV=dev`, `PUBLIC_URL=http://localhost:8080` ve `GOOGLE_APPLICATION_CREDENTIALS="$HOME/.config/ghost-registry/dev.json"` kalsın. İlk seferde `ADMIN_UIDS=` boş olabilir.

```sh
make dev
```

[localhost:8080](http://localhost:8080) üzerinden gerçek Google veya GitHub girişini dene. Kullanıcı adını kaydet. **Authentication → Users** ekranında kendi **User UID** değerini bul, `.env.dev` dosyasındaki `ADMIN_UIDS` alanına yaz ve sunucuyu yeniden başlat. Birden çok UID için virgül kullan. Prod UID’leri farklı olabilir. Admin rolü için e-posta adresi kullanılmaz.

- **Create connection** sonrasında Firestore’da tek bir bağlantı belgesi görmelisin. Aynı hesabın başka bir sekmesinde ikinci bağlantı açılamaz. **Revoke** sonrasında belge silinir.
- Analytics iznini **Allow** ile ver. Sayfayı kullan ve [Google Analytics → Reports → Realtime](https://support.google.com/analytics/answer/9271392) ekranını kontrol et. Tercihi sayfanın altındaki **Analytics settings** bağlantısından değiştirebilirsin.
- Web SDK sayfa ziyaretlerini ve katılımı ölçer. Uygulama başarılı işlemlerde `login`, `sign_up`, `connection_created`, `connection_revoked` ve `images_listed` etkinliklerini gönderir. Özel etkinliklerde kullanıcı adı, e-posta, UID, imaj bilgisi, parola ve CLI anahtarı yoktur.
- GA4 aktif kullanıcı metriği web etkinliğini ölçer. Tarayıcı izin vermezse, takip engellenirse veya kullanıcı yalnızca CLI kullanırsa rakamlar eksik olabilir. O an açık tünelleri **Admin → Active connections → Online** üzerinden kontrol et.
- `make demo` bağımsız ve geçici bir arayüz denemesidir. Gerçek Firebase dev projesine veri göndermez.

## 6. Fly.io dev ve prod

Özel alan adı, sertifika ve DNS adımları için [alan adı rehberini](docs/domain.md) kullan.

Her ortamın tek bir Fly makinesi vardır. Canlı WSS bağlantıları ilgili süreçte tutulur. Yeniden başlatma canlı tünelleri keser. Panelde bekleyen bir oturum kalırsa **Revoke** ile kapat. Kalıcı Fly volume oluşturma. Uygulama dev ve prod için aynı Dockerfile’ı kullanır. Dev yanıtları `noindex` başlığı içerir.

Dev uygulamasını ilk kez kurarken proje kökünde aşağıdaki komutları kullan. Uygulama zaten varsa `fly apps create` satırını atla. `.env.dev` içindeki yerel `PUBLIC_URL` Fly’a aktarılmaz. Alan adı Fly JSON’dan alınır.

```sh
fly auth login
./scripts/fly-config.sh dev --check
fly apps create ghost-registry-dev
./scripts/fly-config.sh dev
fly deploy -c fly.dev.json --ha=false
curl -fsS https://ghost-registry-dev.yazgan.xyz/healthz
```

Prod için 1–5. adımları **ayrı projede** uygula. `.env.prod` içinde prod web ayarlarını, `APP_ENV=prod` ve `GOOGLE_APPLICATION_CREDENTIALS="$HOME/.config/ghost-registry/prod.json"` kullan.

```sh
./scripts/fly-config.sh prod --check
fly apps create ghost-registry
./scripts/fly-config.sh prod
fly deploy -c fly.json --ha=false
fly certs add ghost-registry.yazgan.xyz -a ghost-registry
```

DNS sağlayıcında Fly’ın gösterdiği kayıtları gir. HTTPS hazır olunca `curl -fsS https://ghost-registry.yazgan.xyz/healthz` ile erişimi kontrol et. Bu uç nokta sadece sürecin çalıştığını gösterir. Firebase bağlantısının testi giriş ve kullanıcı adı kaydıdır. Sertifika ve DNS hazırken prod ortamını da gerçek bir girişle doğrula.

Ayar değiştiğinde ilgili `fly-config.sh` komutunu yeniden çalıştır. Betik [Fly secrets](https://fly.io/docs/flyctl/secrets-set/) değerlerini sadece hazırlar. `fly deploy` ile uygula. JSON özel anahtarı standart girdiden okunur. Dev ve prod projelerinin aynı olmadığını ve doğru hesap dosyasını seçtiğini kontrol et.

## Sorun giderme

| Belirti | Kontrol |
| --- | --- |
| `auth/unauthorized-domain` | Authentication → Settings → Authorized domains altında açık sayfanın hostname’i var mı? |
| GitHub callback hatası | GitHub OAuth uygulamasındaki callback Firebase’in ilgili ortam için gösterdiği URL ile aynı mı? |
| `PermissionDenied` | Service account rolü, Project ID ve Firestore’un `(default)` veritabanı doğru mu? |
| Analytics görünmüyor | Doğru GA4 mülkü, doğru ölçüm kimliği, tarayıcı izni ve reklam engelleyici ayarlarını kontrol et. |
| 8080 kullanımda | Açık demo veya eski sunucu sürecini kapat. `make dev` çalıştır. |

Firestore’a her okuma ve yazma kullanım olarak yansır. Panel, etkin bağlantı yokken düzenli sorgu göndermez. İmaj katmanları Firebase’e gönderilmez. [Firestore fiyatlandırması](https://firebase.google.com/docs/firestore/pricing) ve [Fly.io trafik maliyetlerini](https://fly.io/docs/about/pricing/) izle.
