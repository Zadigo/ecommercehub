from django.contrib import admin
from django.urls import path

from shopapi.rpc import server

urlpatterns = [
    path("rpc/", server.server.view),
    path("admin/", admin.site.urls),
]
