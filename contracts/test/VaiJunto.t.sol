// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "../src/VaiJuntoToken.sol";
import "../src/IdentityRegistry.sol";
import "../src/VaiJuntoReputation.sol";
import "../src/VaiJuntoEscrow.sol";

interface Vm {
    function prank(address msgSender) external;
    function warp(uint256 newTimestamp) external;
    function expectRevert(bytes calldata revertData) external;
}

contract VaiJuntoTest {
    Vm private constant vm = Vm(address(uint160(uint256(keccak256("hevm cheat code")))));

    VaiJuntoToken private token;
    IdentityRegistry private identity;
    VaiJuntoReputation private reputation;
    VaiJuntoEscrow private escrow;

    address private passenger = address(0x1001);
    address private driverA = address(0x2001);
    address private driverB = address(0x2002);
    address private companyA = address(0x3001);
    address private companyB = address(0x3002);
    address private attacker = address(0x9999);

    function setUp() public {
        vm.warp(1_700_000_000);
        token = new VaiJuntoToken();
        identity = new IdentityRegistry();
        reputation = new VaiJuntoReputation();
        escrow = new VaiJuntoEscrow(address(token), address(reputation));
        reputation.setEscrow(address(escrow));
    }

    function _buildTwoSegmentInput(uint256 departure)
        internal
        view
        returns (VaiJuntoEscrow.SegmentInput[] memory segs)
    {
        segs = new VaiJuntoEscrow.SegmentInput[](2);
        segs[0] = VaiJuntoEscrow.SegmentInput({
            segmentId: keccak256("seg-1"),
            driver: driverA,
            company: companyA,
            priceCents: 3500,
            departureAt: departure
        });
        segs[1] = VaiJuntoEscrow.SegmentInput({
            segmentId: keccak256("seg-2"),
            driver: driverB,
            company: companyB,
            priceCents: 6500,
            departureAt: departure + 2 hours
        });
    }

    function testTokenMintTransferAndPreventDoubleSpend() public {
        token.mint(passenger, 15000);
        assert(token.balanceOf(passenger) == 15000);
        assert(token.decimals() == 2);

        vm.prank(passenger);
        token.approve(address(escrow), type(uint256).max);

        uint256 dep = block.timestamp + 48 hours;
        VaiJuntoEscrow.SegmentInput[] memory segs = _buildTwoSegmentInput(dep);

        bytes32 it1 = keccak256("it-double-1");
        vm.prank(passenger);
        escrow.createItinerary(it1, segs);

        assert(token.balanceOf(passenger) == 5000);
        assert(token.balanceOf(address(escrow)) == 10000);

        // 2a reserva com saldo insuficiente deve reverter sem alterar o restante
        bytes32 it2 = keccak256("it-double-2");
        vm.prank(passenger);
        vm.expectRevert("Insufficient balance");
        escrow.createItinerary(it2, segs);

        assert(token.balanceOf(passenger) == 5000);
        assert(escrow.getItinerary(it2).status == VaiJuntoEscrow.ItineraryStatus.NONE);
    }

    function testEscrowAllOrNothingSettlementBySegment() public {
        token.mint(passenger, 20000);
        vm.prank(passenger);
        token.approve(address(escrow), 10000);

        bytes32 itId = keccak256("it-all-or-nothing");
        uint256 dep = block.timestamp + 24 hours;
        vm.prank(passenger);
        escrow.createItinerary(itId, _buildTwoSegmentInput(dep));

        assert(token.balanceOf(address(escrow)) == 10000);
        assert(token.balanceOf(driverA) == 0);
        assert(token.balanceOf(driverB) == 0);

        // Motorista A conclui trecho 0 -> dinheiro permanece retido no Escrow!
        vm.prank(driverA);
        escrow.completeSegment(itId, 0);

        assert(token.balanceOf(address(escrow)) == 10000);
        assert(token.balanceOf(driverA) == 0);
        assert(token.balanceOf(driverB) == 0);
        assert(escrow.getItinerary(itId).status == VaiJuntoEscrow.ItineraryStatus.ACTIVE);

        // Somente quando motorista B conclui o ultimo trecho, todos recebem atomicamente
        vm.prank(driverB);
        escrow.completeSegment(itId, 1);

        assert(token.balanceOf(address(escrow)) == 0);
        assert(token.balanceOf(driverA) == 3500);
        assert(token.balanceOf(driverB) == 6500);
        assert(escrow.getItinerary(itId).status == VaiJuntoEscrow.ItineraryStatus.SETTLED);
    }

    function testPassengerCancellationRules() public {
        token.mint(passenger, 30000);
        vm.prank(passenger);
        token.approve(address(escrow), 30000);

        // Faixa 1: > 24h -> reembolso 100%
        bytes32 itEarly = keccak256("it-cancel-early");
        vm.prank(passenger);
        escrow.createItinerary(itEarly, _buildTwoSegmentInput(block.timestamp + 30 hours));
        vm.prank(passenger);
        escrow.cancelByPassenger(itEarly);

        assert(token.balanceOf(passenger) == 30000);
        assert(token.balanceOf(driverA) == 0);
        assert(token.balanceOf(driverB) == 0);
        assert(reputation.getSummary(passenger).lateCancelledCount == 0);

        // Faixa 2: 2h..24h (6h antes) -> devolve 70% e retem 30% proporcional aos motoristas
        bytes32 itMid = keccak256("it-cancel-mid");
        vm.prank(passenger);
        escrow.createItinerary(itMid, _buildTwoSegmentInput(block.timestamp + 6 hours));
        vm.prank(passenger);
        escrow.cancelByPassenger(itMid);

        assert(token.balanceOf(driverA) == 1050); // 30% de 3500
        assert(token.balanceOf(driverB) == 1950); // 30% de 6500
        assert(token.balanceOf(passenger) == 27000); // perdeu apenas 3000
        assert(reputation.getSummary(passenger).lateCancelledCount == 0);

        // Faixa 3: < 2h (30min antes) -> retem 100% e grava LATE_CANCELLATION
        bytes32 itLate = keccak256("it-cancel-late");
        vm.prank(passenger);
        escrow.createItinerary(itLate, _buildTwoSegmentInput(block.timestamp + 30 minutes));
        vm.prank(passenger);
        escrow.cancelByPassenger(itLate);

        assert(token.balanceOf(driverA) == 1050 + 3500);
        assert(token.balanceOf(driverB) == 1950 + 6500);
        assert(token.balanceOf(passenger) == 17000);
        assert(reputation.getSummary(passenger).lateCancelledCount == 1);
    }

    function testCannotCancelAfterSegmentCompleted() public {
        token.mint(passenger, 10000);
        vm.prank(passenger);
        token.approve(address(escrow), 10000);

        bytes32 itId = keccak256("it-in-progress");
        vm.prank(passenger);
        escrow.createItinerary(itId, _buildTwoSegmentInput(block.timestamp + 48 hours));

        vm.prank(driverA);
        escrow.completeSegment(itId, 0);

        vm.prank(passenger);
        vm.expectRevert("Segment already completed");
        escrow.cancelByPassenger(itId);

        vm.prank(driverB);
        vm.expectRevert("Segment already completed");
        escrow.cancelByDriver(itId, 1);
    }

    function testDriverCancellationRefundAndReputation() public {
        token.mint(passenger, 10000);
        vm.prank(passenger);
        token.approve(address(escrow), 10000);

        bytes32 itId = keccak256("it-driver-cancel");
        vm.prank(passenger);
        escrow.createItinerary(itId, _buildTwoSegmentInput(block.timestamp + 24 hours));

        // Outro usuario nao pode cancelar como motorista do trecho 0
        vm.prank(attacker);
        vm.expectRevert("Only segment driver");
        escrow.cancelByDriver(itId, 0);

        vm.prank(driverA);
        escrow.cancelByDriver(itId, 0);

        assert(token.balanceOf(passenger) == 10000);
        assert(escrow.getItinerary(itId).status == VaiJuntoEscrow.ItineraryStatus.CANCELLED_BY_DRIVER);
        assert(reputation.getSummary(driverA).driverCancelledCount == 1);
    }

    function testNoShowPayoutRefundAndBlocksRating() public {
        token.mint(passenger, 10000);
        vm.prank(passenger);
        token.approve(address(escrow), 10000);

        bytes32 itId = keccak256("it-noshow");
        vm.prank(passenger);
        escrow.createItinerary(itId, _buildTwoSegmentInput(block.timestamp + 1 hours));

        vm.prank(driverA);
        escrow.reportNoShow(itId, 0, "Nao compareceu ao ponto");

        assert(token.balanceOf(driverA) == 3500);
        assert(token.balanceOf(passenger) == 6500);
        assert(reputation.getSummary(passenger).noShowCount == 1);

        // Passageiro com no-show NAO pode avaliar o motorista
        vm.prank(passenger);
        vm.expectRevert("Segment not completed");
        reputation.rateDriver(itId, 0, 1, "Quero avaliar mesmo faltando");

        // Motorista pode avaliar passageiro mesmo em no-show
        vm.prank(driverA);
        reputation.ratePassenger(itId, 0, 1, "Faltou sem avisar");
        assert(reputation.getSummary(passenger).totalRatings == 1);
    }

    function testReputationComplaintsAndAntiImpersonation() public {
        token.mint(passenger, 10000);
        vm.prank(passenger);
        token.approve(address(escrow), 10000);

        bytes32 itId = keccak256("it-reputation");
        vm.prank(passenger);
        escrow.createItinerary(itId, _buildTwoSegmentInput(block.timestamp + 24 hours));

        // Atacante tentando concluir trecho ou avaliar em nome de outro falha
        vm.prank(attacker);
        vm.expectRevert("Only segment driver");
        escrow.completeSegment(itId, 0);

        // Motorista A conclui trecho 0 -> passageiro ja pode avaliar o trecho 0
        vm.prank(driverA);
        escrow.completeSegment(itId, 0);

        vm.prank(attacker);
        vm.expectRevert("Only itinerary passenger");
        reputation.rateDriver(itId, 0, 5, "Impersonacao");

        vm.prank(passenger);
        reputation.rateDriver(itId, 0, 5, "Excelente motorista A");

        // Avaliacao duplicada bloqueada
        vm.prank(passenger);
        vm.expectRevert("Already rated");
        reputation.rateDriver(itId, 0, 4, "Duplicada");

        // Motorista avalia passageiro e passageiro registra denuncia contra driverB
        vm.prank(driverA);
        reputation.ratePassenger(itId, 0, 4, "Educado");

        vm.prank(passenger);
        reputation.fileComplaint(itId, 1, driverB, "Atraso excessivo na conexao");

        // Terceiro sem vinculo nao pode denunciar
        vm.prank(attacker);
        vm.expectRevert("No trip relationship");
        reputation.fileComplaint(itId, 1, driverB, "Denuncia falsa");

        VaiJuntoReputation.ReputationSummary memory sumA = reputation.getSummary(driverA);
        VaiJuntoReputation.ReputationSummary memory sumB = reputation.getSummary(driverB);
        VaiJuntoReputation.ReputationSummary memory sumP = reputation.getSummary(passenger);
        assert(sumA.totalRatings == 1 && sumA.scoreSum == 5);
        assert(sumB.complaintCount == 1);
        assert(sumP.totalRatings == 1 && sumP.scoreSum == 4);
    }

    function testIdentityRegistryGlobalAndAntiReset() public {
        bytes32 cpfHash = keccak256("12345678900");

        vm.prank(driverA);
        identity.register(cpfHash, "empresa-a", 2);
        assert(identity.isRegistered(driverA));
        assert(identity.resolveWallet(cpfHash) == driverA);

        // Mesmo usuario tentando criar nova carteira na empresa-b para apagar reputacao falha!
        address newWallet = address(0x2099);
        vm.prank(newWallet);
        vm.expectRevert("Identity already registered");
        identity.register(cpfHash, "empresa-b", 2);

        // Usuario pode atualizar sua empresa mantendo a mesma carteira e reputacao
        vm.prank(driverA);
        identity.updateCompany("empresa-b");
        assert(
            keccak256(bytes(identity.getIdentity(driverA).companyId)) == keccak256(bytes("empresa-b"))
        );
    }
}
