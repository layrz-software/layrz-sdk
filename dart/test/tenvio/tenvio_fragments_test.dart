import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

String _compose(GqlFragment fragment) {
  return (GqlQuery(variables: [], name: 'probe')..add(GqlField(name: 'result', fragment: fragment))).generated;
}

void main() {
  group('Tenvio fragments', () {
    test('every fragment is named and typed after the backend type', () {
      final expected = {
        TenvioCustomProperty.fragment: 'fragment tenvioCustomPropertyFragment on TenvioCustomProperty',
        TenvioMatrixItem.fragment: 'fragment tenvioMatrixItemFragment on TenvioMatrixItem',
        TenvioItem.fragment: 'fragment tenvioItemFragment on TenvioItem',
        TenvioOrder.fragment: 'fragment tenvioOrderFragment on TenvioOrder',
        TenvioPackage.fragment: 'fragment tenvioPackageFragment on TenvioPackage',
        TenvioPackageHistory.fragment: 'fragment tenvioPackageHistoryFragment on PackageHistory',
        TenvioPackageHistory.detailedFragment: 'fragment tenvioPackageHistoryDetailedFragment on PackageHistory',
        TrackedTenvioPackage.fragment: 'fragment trackedTenvioPackageFragment on TrackedTenvioPackage',
        TenvioDispatchGuide.fragment: 'fragment tenvioDispatchGuideFragment on TenvioDispatchGuide',
        TenvioDriver.fragment: 'fragment tenvioDriverFragment on TenvioDriver',
        TenvioMonitorAccess.fragment: 'fragment tenvioMonitorAccessFragment on TenvioMonitorAccess',
        TenvioUnregisteredUser.fragment: 'fragment tenvioUnregisteredUserFragment on TenvioUnregisteredUser',
      };

      expected.forEach((fragment, header) {
        expect(_compose(fragment), contains(header));
      });
    });

    test('no fragment selects fields that the backend does not have', () {
      final fragments = [
        TenvioMatrixItem.fragment,
        TenvioItem.fragment,
        TenvioOrder.fragment,
        TenvioPackage.fragment,
        TenvioPackageHistory.detailedFragment,
        TrackedTenvioPackage.fragment,
        TenvioDispatchGuide.fragment,
        TenvioDriver.fragment,
      ];

      for (final fragment in fragments) {
        final body = _compose(fragment);
        for (final field in ['movements', 'packedImage', 'tenvioPhone', 'apiToken', 'packagedId']) {
          expect(body, isNot(contains(field)), reason: '${fragment.name} selects $field');
        }
      }
    });

    test('the package fragment composes its nested selections once', () {
      final body = _compose(TenvioPackage.fragment);

      expect(body, contains('fragment avatarFragment on Avatar'));
      expect(body, contains('fragment tenvioUnregisteredUserFragment on TenvioUnregisteredUser'));
      expect(body, contains('...tenvioUnregisteredUserFragment'));
      expect('fragment avatarFragment'.allMatches(body), hasLength(1));
      for (final field in ['trackingId', 'dropOffFailedReason', 'isCurrent', 'orderId', 'tenvioAddressIsPlusCode']) {
        expect(body, contains(field));
      }
    });

    test('the dispatch guide fragment nests the package fragment', () {
      final body = _compose(TenvioDispatchGuide.fragment);

      expect(body, contains('fragment tenvioPackageFragment on TenvioPackage'));
      expect(body, contains('...tenvioPackageFragment'));
      expect(
        body.indexOf('fragment tenvioPackageFragment'),
        lessThan(body.indexOf('fragment tenvioDispatchGuideFragment')),
      );
      for (final field in ['ownerId', 'packagesIds', 'hasRoute', 'loaderId']) {
        expect(body, contains(field));
      }
    });

    test('the item and matrix fragments select the custom properties definition', () {
      for (final fragment in [TenvioMatrixItem.fragment, TenvioItem.fragment]) {
        final body = _compose(fragment);
        expect(body, contains('fragment tenvioCustomPropertyFragment on TenvioCustomProperty'));
        expect(body, contains('defaultValue'));
      }
      expect(_compose(TenvioItem.fragment), contains('status'));
      expect(_compose(TenvioItem.fragment), contains('packageId'));
    });

    test('the tracked package fragment uses the public history selection', () {
      final body = _compose(TrackedTenvioPackage.fragment);

      expect(body, contains('...tenvioPackageHistoryFragment'));
      expect(body, isNot(contains('madeBy')));
      expect(_compose(TenvioPackageHistory.detailedFragment), contains('madeById'));
    });
  });
}
