class Ogrenci:
    def __init__(self, ad, yas):
        self.ad = ad
        self.yas = yas          # setter üzerinden geçer, doğrulama burada da çalışır

    @property
    def yas(self):              # getter: o.yas okunurken çalışır
        return self._yas

    @yas.setter
    def yas(self, deger):       # setter: o.yas = ... yazılırken çalışır
        if deger < 0:
            raise ValueError("Yaş negatif olamaz")
        self._yas = deger

o = Ogrenci("Ayşe", 22)
print(o.yas)      # 22
o.yas = 23        # setter çalışır
o.yas = -5        # ValueError: Yaş negatif olamaz

#yas: Bu senin dışarıya açtığın "kapı"dır. (Property)

#_yas: Bu ise içeride, arka planda veriyi gerçekten sakladığın "kasa"dır. (Alt çizgili değişken)

