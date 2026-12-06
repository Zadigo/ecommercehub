from django.contrib import admin
from django.urls import path
from rpc import server

urlpatterns = [
    path("rpc/", server.view),
    path("admin/", admin.site.urls),
]
