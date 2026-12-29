from django.urls import path
from .views import decision_form, make_decision

urlpatterns = [
    path('decision-form/', decision_form, name='decision_form'),
    path('make-decision/', make_decision, name='make_decision'),
]
