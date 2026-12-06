from django.db import models
from django_prometheus.models import ExportModelOperationsMixin


class AbstractProduct(models.Model):
    name = models.CharField(max_length=100)

    class Meta:
        abstract = True

    def __str__(self):
        return self.name


class Clothe(ExportModelOperationsMixin("clothes"), AbstractProduct):
    pass
