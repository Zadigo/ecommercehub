from django.contrib import admin

from shop.models import Clothe


@admin.register(Clothe)
class ShopAdmin(admin.ModelAdmin):
    list_display = ("id", "name")
