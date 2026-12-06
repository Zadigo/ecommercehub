from django.db import models
from django_prometheus.models import ExportModelOperationsMixin


class AbstractProduct(models.Model):
    class Meta:
        abstract = True


class Clothe(ExportModelOperationsMixin("clothes"), AbstractProduct):
    name = models.CharField(max_length=100)

    def __str__(self):
        return self.name
