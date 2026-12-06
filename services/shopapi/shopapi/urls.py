from django.contrib import admin
from django.urls import include, path
from django.views.decorators.csrf import csrf_exempt
from graphene_django.views import GraphQLView
from oauth2_provider import urls as oauth2_urls

from shopapi.rpc import server
from shopapi.views import GrantedView, HomeView

urlpatterns = [
    path("graphql/", csrf_exempt(GraphQLView.as_view(graphiql=True))),
    path("granted/", GrantedView.as_view(), name="outh_granted"),
    path("o/", include(oauth2_urls)),
    path("rpc/", server.server.view),
    path("admin/", admin.site.urls),
    path("", HomeView.as_view(), name="home"),
]
