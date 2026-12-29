from django.shortcuts import render
from django.http import HttpResponse
from .models import UserDecision

def decision_form(request):
    return render(request, 'decision_tree_app/decision_form.html')

def make_decision(request):
    if request.method == 'POST':
        muhasebe = int(request.POST['muhasebe'])
        yazilim = int(request.POST['yazilim'])
        grafik_tasarim = int(request.POST['grafik_tasarim'])

        # Bu noktada, scikit-learn ile eğitilmiş bir karar ağacı modelini kullanarak tahmin yapmalısınız.
        # Burada model eğitimi ve kullanımı için bir örnek yok; gerçek bir modelinizi buraya entegre etmelisiniz.

        # Aşağıdaki satır sadece bir örnektir, gerçek bir modelle değiştirilmelidir.
        recommended_department = "Yazılım"

        # Tahmin sonucunu kullanarak bir HttpResponse oluşturun.
        return HttpResponse(f"Önerilen Departman: {recommended_department}")

    return HttpResponse("Geçersiz istek.")
