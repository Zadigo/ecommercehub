from django.contrib import admin
from django.urls import include, path
from oauth2_provider import urls as oauth2_urls

from shopapi.rpc import server
from shopapi.views import GrantedView, HomeView

urlpatterns = [
    path("granted/", GrantedView.as_view(), name="outh_granted"),
    path("", HomeView.as_view(), name="home"),
    path("o/", include(oauth2_urls)),
    path("rpc/", server.server.view),
    path("admin/", admin.site.urls),
]
