import tarfile


def extract_from_context_manager(path, destination, selected):
    with tarfile.open(path) as archive:
        # ok: tarfile-extractall-traversal
        archive.extractall(destination, filter="data", members=None)
        # ruleid: tarfile-extractall-traversal
        archive.extractall(destination)
        # ruleid: tarfile-extractall-traversal
        archive.extractall(destination, members=selected, filter="fully_trusted")
        # ok: tarfile-extractall-traversal
        archive.extractall(destination, filter=tarfile.data_filter)


def extract_from_chained_open(path, destination):
    # ruleid: tarfile-extractall-traversal
    tarfile.open(path).extractall(destination)
    # ok: tarfile-extractall-traversal
    tarfile.open(path).extractall(destination, filter="data")
    # ruleid: tarfile-extractall-traversal
    tarfile.open(path).extractall(destination, filter="tar")
    # ok: tarfile-extractall-traversal
    tarfile.open(path).extractall(destination, filter=tarfile.data_filter)


def extract_from_assigned_archive(fileobj, destination, selected, custom_filter):
    archive = tarfile.open(mode="r", fileobj=fileobj)
    # ruleid: tarfile-extractall-traversal
    archive.extractall(destination)
    # ok: tarfile-extractall-traversal
    archive.extractall(destination, filter="data")
    # ruleid: tarfile-extractall-traversal
    archive.extractall(destination, filter=None)
    # ruleid: tarfile-extractall-traversal
    archive.extractall(members=None, numeric_owner=True, path=destination)
    # ruleid: tarfile-extractall-traversal
    archive.extractall(destination, members=selected)
    # ok: tarfile-extractall-traversal
    archive.extractall(destination, members=selected, filter=tarfile.data_filter)
    # ruleid: tarfile-extractall-traversal
    archive.extractall(destination, filter=custom_filter)


def extract_from_other_archive(path, other, destination):
    with tarfile.open(path) as archive:
        # ok: tarfile-extractall-traversal
        other.extractall(destination)
        # ruleid: tarfile-extractall-traversal
        archive.extractall(destination, filter="fully_trusted")
