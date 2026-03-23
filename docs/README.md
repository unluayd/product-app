# product-app — Dokümantasyon dizini

Bu klasördeki belgeler, projeyi **sıfırdan öğrenen biri** için **kolaydan zora** sırayla yazılmıştır.

## Okuma sırası

| Sıra | Dosya | Ne anlatıyor? |
|------|--------|----------------|
| 1 | [01-giris-temel-kavramlar.md](01-giris-temel-kavramlar.md) | API, veritabanı, “katman” gibi temel kavramlar; günlük hayattan benzetmeler |
| 2 | [02-bu-proje-ne-yapiyor.md](02-bu-proje-ne-yapiyor.md) | Bu uygulamanın işi, kullandığı araçlar, çalıştırma özeti |
| 3 | [03-klasorler-ve-dosyalar.md](03-klasorler-ve-dosyalar.md) | Her klasör ve önemli dosya neden var; tek tek rehber |
| 4 | [04-mimari-ve-katmanlar.md](04-mimari-ve-katmanlar.md) | Mimari şema, bağımlılık yönü, neden böyle ayrıldı |
| 5 | [05-veri-akisi-orneklerle.md](05-veri-akisi-orneklerle.md) | İstek → controller → service → repository → PostgreSQL; örnek HTTP ve JSON |
| 6 | [06-testler-ve-veri-akislari.md](06-testler-ve-veri-akislari.md) | Birim testi vs entegrasyon testi; sahte depo; test verisi nasıl akıyor |
| 7 | [07-adim-adim-calisitirma-rehberi.md](07-adim-adim-calisitirma-rehberi.md) | Kurulumdan `go run .` ve doğrulamaya kadar tüm adımlar; sorun giderme |

İstersen doğrudan ilgilendiğin başlığa atlayabilirsin; yine de ilk kez bakıyorsan **01’den başlaman** daha az karışıklık yaratır. **Projeyi çalıştırmak** için doğrudan **[07-adim-adim-calisitirma-rehberi.md](07-adim-adim-calisitirma-rehberi.md)** dosyasına gidebilirsin.

## Kaynak kod — satır satır açıklamalar

Her Go dosyası için ayrı teknik belge: **[kod-aciklamalari/README.md](kod-aciklamalari/README.md)** (indeks ve dosya listesi).
