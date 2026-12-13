import logging
from typing import Any

from . import util
from .spec_loader import SpecLoader
from .types import (
    AccessFunctionArgument,
    AccessVariable,
    BlockCall,
    BlockSpec,
    ClickedScript,
    CustomBlockDeclaration,
    CustomBlockInput,
    Expression,
    ForeverStatement,
    IfElseStatement,
    IfStatement,
    InputTypes,
    MenuValue,
    NumberLiteral,
    ParsedSprite,
    ParsedStage,
    ProcedureCall,
    RepeatStatement,
    RepeatUntilStatement,
    ScratchBlock,
    ScratchCostume,
    ScratchLiteral,
    ScratchSprite,
    ScratchStage,
    ScratchTarget,
    Statement,
    StringLiteral,
    TargetScript,
    TraditionalStatement,
    ValueType,
    WaitUntilStatement,
    WhenGreenFlagScript,
    WhenIReceiveBroadcastScript,
    WhenKeyPressedScript,
)

logger = logging.getLogger(__name__)


def parse_costumes(costumes: list[dict[str, Any]]) -> list[ScratchCostume]:
    """Parse the costumes to a list of ScratchCostumes"""
    new_costumes_list: list[ScratchCostume] = []
    for costume in costumes:
        new_costumes_list.append(
            ScratchCostume(
                name=costume["name"],
                bitmap_resolution=costume.get("bitmapResolution"),
                data_format=costume["dataFormat"],
                asset_id=costume["assetId"],
                rotation_centre_x=costume["rotationCenterX"],
                rotation_centre_y=costume["rotationCenterY"],
            )
        )
    return new_costumes_list


def parse_block(block_dict: dict[str, Any]) -> ScratchBlock:
    """Parse a block dict to ScratchBlock"""
    return ScratchBlock(
        opcode=block_dict["opcode"],
        next=block_dict.get("next"),
        parent=block_dict.get("parent"),
        inputs=block_dict.get("inputs", {}),
        fields=block_dict.get("fields", {}),
        top_level=block_dict.get("topLevel", False),
        mutation=block_dict.get("mutation"),
    )


def parse_blocks(blocks_dict: dict[str, dict[str, Any]]) -> dict[str, ScratchBlock]:
    """Parse a target's blocks to dict of strings -> ScratchBlocks"""
    blocks: dict[str, ScratchBlock] = {}
    for key, value in blocks_dict.items():
        blocks[key] = parse_block(value)
    return blocks


class Parser:
    """Class that handles parsing of scratch sb3 json dictionaries into useful raylcat structures"""

    def __init__(self):
        self.scratchISA_prefix: str = "scratch"
        self.spec_loader: SpecLoader = SpecLoader()
        self.specs: dict[str, BlockSpec] = self.spec_loader.get_specs()

    def get_stage(self, json_dict: dict[str, Any]) -> ScratchStage:
        """Parse the stage to a ScratchStage"""
        for target in json_dict["targets"]:
            if target["isStage"]:
                logger.debug("Getting stage as ScratchStage")
                stage_dict = target
                return ScratchStage(
                    name="Stage",
                    blocks=parse_blocks(stage_dict["blocks"]),
                    current_costume=stage_dict["currentCostume"],
                    costumes=parse_costumes(stage_dict["costumes"]),
                    variables=stage_dict["variables"],
                    lists=stage_dict["lists"],
                )
        raise ValueError("No stage in sb3")

    def get_sprites(self, json_dict: dict[str, Any]) -> list[ScratchSprite]:
        """Parse sb3 sprites json into ScratchSprites"""
        sprites: list[ScratchSprite] = []
        for sprite_dict in json_dict["targets"]:
            if not sprite_dict["isStage"]:
                logger.debug(f"Getting sprite {sprite_dict['name']} as ScratchSprite")
                sprites.append(
                    ScratchSprite(
                        # Do not clean the name yet - see L140
                        name=sprite_dict["name"],
                        blocks=parse_blocks(sprite_dict["blocks"]),
                        current_costume=sprite_dict["currentCostume"],
                        visible=sprite_dict["visible"],
                        x=sprite_dict["x"],
                        y=sprite_dict["y"],
                        size=sprite_dict["size"],
                        direction=sprite_dict["direction"],
                        layer_order=sprite_dict["layerOrder"],
                        costumes=parse_costumes(sprite_dict["costumes"]),
                        variables=sprite_dict["variables"],
                        lists=sprite_dict["lists"],
                    )
                )
        return sprites

    def parse_sprites(self, sprites: list[ScratchSprite]) -> list[ParsedSprite]:
        """Parse the sprites to a list of ScratchSprites"""
        parsed_sprites: list[ParsedSprite] = []
        for sprite in sprites:
            logger.debug(f"Parsing sprite {sprite.name}")
            parsed_sprites.append(
                ParsedSprite(
                    # Now we clean the name
                    name=util.clean_name(sprite.name),
                    current_costume=sprite.current_costume,
                    visible=sprite.visible,
                    x=sprite.x,
                    y=sprite.y,
                    size=sprite.size,
                    direction=sprite.direction,
                    layer_order=sprite.layer_order,
                    costumes=sprite.costumes,
                    variables=self.parse_initial_variables(sprite),
                    lists=self.parse_initial_lists(sprite),
                    scripts=self.parse_target_scripts(sprite),
                )
            )
        return parsed_sprites

    def parse_stage(self, stage: ScratchStage) -> ParsedStage:
        """Parse stage variables, lists and scripts into AST structures"""
        logger.debug("Parsing stage")
        return ParsedStage(
            name=stage.name,
            current_costume=stage.current_costume,
            costumes=stage.costumes,
            variables=self.parse_initial_variables(stage),
            lists=self.parse_initial_lists(stage),
            scripts=self.parse_target_scripts(stage),
        )

    def parse_initial_variables(
        self, target: ScratchTarget
    ) -> dict[str, ScratchLiteral]:
        """Parse the variables encoded into the json into literals"""
        initial_variables: dict[str, ScratchLiteral] = {}
        for value in target.variables.values():
            name: str = value[0]
            real_value = value[1]
            if isinstance(real_value, str):
                initial_variables[name] = StringLiteral(real_value)
            elif isinstance(real_value, (int, float)):
                initial_variables[name] = NumberLiteral(real_value)
            else:
                raise TypeError(
                    f"Variable {name} is of unexpected type {type(real_value)}"
                )
        return initial_variables

    def parse_initial_lists(
        self, target: ScratchTarget
    ) -> dict[str, list[ScratchLiteral]]:
        """Parse the lists encoded into the json into literals"""
        generated_lists: dict[str, list[ScratchLiteral]] = {}
        for scratch_list in target.lists.values():
            this_list: list[ScratchLiteral] = []
            name: str = scratch_list[0]
            for value in scratch_list[1]:
                real_value = value  # [1]
                if isinstance(real_value, str):
                    this_list.append(StringLiteral(real_value))
                elif isinstance(real_value, (int, float)):
                    this_list.append(NumberLiteral(real_value))
                else:
                    raise TypeError(
                        f"Variable {name} is of unexpected type {type(real_value)}"
                    )
            generated_lists[name] = this_list
        return generated_lists

    def parse_input(
        self, target: ScratchTarget, block: ScratchBlock, input_name: str
    ) -> Expression:
        """Parse a block's input name to an Expression. Needs work."""
        logger.debug(f"Parsing input {input_name} of {block.opcode}")
        assert block.inputs is not None, "Block with no inputs passed to parse_input"
        input_contents = block.inputs[input_name]
        input_type = input_contents[0]
        if input_type == 1:  # Literal value? Except sometimes it isn't
            input_value = input_contents[1]
            if isinstance(input_value, list):  # Input is an actual literal
                value_type = input_value[0]
                value = input_value[1]

                if value_type in [
                    InputTypes.STRING,
                    InputTypes.BROADCAST,
                    InputTypes.COLOUR,
                ]:  # String literal or broadcast name. Both can be strings.
                    return StringLiteral(value)

                elif value_type in [
                    InputTypes.NUMBER,
                    InputTypes.POSITIVE_NUMBER,
                    InputTypes.POSITIVE_INTEGER,
                    InputTypes.INTEGER,
                    InputTypes.ANGLE,
                ]:  # Number, positive number or positive integer respectively
                    return NumberLiteral(value)

                else:
                    raise ValueError(
                        f"Unimplemented value type: {value_type} in {block.opcode} input {input_name} sprite {target.name}"
                    )

            elif isinstance(input_value, str):
                # Is a reference to another block
                spec = self.specs[target.blocks[input_value].opcode]
                referenced_block = target.blocks[input_value]
                if spec.is_menu:
                    # This solution is extremely inelegant and janky
                    assert referenced_block.fields is not None, (
                        f"Block menu {input_value} has no fields."
                    )
                    return MenuValue(next(iter(referenced_block.fields.values()))[0])
                else:
                    return self.parse_block(referenced_block, target)
            else:
                raise ValueError(
                    "input_value is of unexpected type: " + str(type(input_value))
                )
        elif (
            input_type == 2
        ):  # Block sits ontop of another default value? 2 is used in if statements.
            return self.parse_block(target.blocks[input_contents[1]], target)
        elif input_type == 3:  # Variable shadows default value?
            if isinstance(input_contents[1], list) and input_contents[1][0] == 12:
                return AccessVariable(variable_name=input_contents[1][1])
            elif isinstance(input_contents[1], str):
                return self.parse_block(target.blocks[input_contents[1]], target)
            raise ValueError(
                "input_contents[1] is of unexpected type: "
                + str(type(input_contents[1]))
            )
        else:
            raise ValueError(
                f"unimplemented input type: {input_type} in {block.opcode} input {input_name}"
            )

    def parse_inputs(
        self, target: ScratchTarget, block: ScratchBlock
    ) -> dict[str, Expression] | None:
        """Parse all of a block's inputs to a dict of names to Expressions."""
        if block.inputs is None:
            return None
        args: dict[str, Expression] = {}
        for k in block.inputs:
            args[k] = self.parse_input(target, block, k)
        return args

    def parse_fields(self, block: ScratchBlock) -> dict[str, Expression] | None:
        """Parse all of a block's fields to a dict of names to Expressions."""
        if block.fields is None:
            return None

        args: dict[str, Expression] = {}

        for k, v in block.fields.items():
            logger.debug(f"Parsing field {k} of {block.opcode}")
            args[k] = StringLiteral(v[0])

        return args

    def parse_block(self, block: ScratchBlock, target: ScratchTarget) -> Expression:
        """Parse a block to a BlockCall"""
        logger.debug(f"Parsing block of opcode {block.opcode}")
        if block.opcode in [
            "argument_reporter_string_number",
            "argument_reporter_boolean",
        ]:
            assert block.fields is not None, (
                f"block of {block.opcode} is grabbing a function argument value but does not have a fields attribute"
            )
            return AccessFunctionArgument(block.fields["VALUE"][0])
        return BlockCall(
            opcode=block.opcode,
            fields=self.parse_fields(block),
            inputs=self.parse_inputs(target, block),
        )

    def parse_stack(
        self, target: ScratchTarget, starting_block_id: str
    ) -> list[Statement]:
        """Parse a stack to a list of Statements."""
        logger.debug(
            f"Parsing target {target.name} stack starting with block id {starting_block_id} opcode {target.blocks[starting_block_id].opcode}"
        )
        stack_list: list[Statement] = []
        current_block = target.blocks[starting_block_id]

        while not current_block is None:
            stack_list.append(self.parse_statement(current_block, target))
            if current_block.next is None:
                break
            current_block = target.blocks[current_block.next]
        return stack_list

    def parse_statement(self, block: ScratchBlock, target: ScratchTarget) -> Statement:
        """Parse an 'scratch block shape'-agnostic ScratchBlock into a Statement. Handles if/else/forever etc"""
        if block.opcode == "control_forever":
            logger.debug("Forever block detected.")
            assert block.inputs is not None, (
                "Forever block has no inputs and therefore no substack."
            )
            return ForeverStatement(
                body=self.parse_stack(target, util.get_substack_first_block_id(block))
            )
        elif block.opcode == "control_if":
            logger.debug("If statement detected.")
            assert block.inputs is not None, (
                "If block has no inputs and therefore no substack or condition."
            )
            return IfStatement(
                condition=self.parse_input(target, block, "CONDITION"),
                body=self.parse_stack(target, util.get_substack_first_block_id(block)),
            )
        elif block.opcode == "control_if_else":
            logger.debug("If/else statement detected.")
            assert block.inputs is not None, (
                "If/else block has no inputs and therefore no substack or condition."
            )
            return IfElseStatement(
                condition=self.parse_input(target, block, "CONDITION"),
                then_body=self.parse_stack(
                    target, util.get_substack_first_block_id(block)
                ),
                else_body=self.parse_stack(target, block.inputs["SUBSTACK2"][1]),
            )
        elif block.opcode == "control_repeat":
            logger.debug("repeat x times block detected.")
            assert block.inputs is not None, (
                "Repeat block has no inputs and therefore no number of repetitions or substack"
            )
            return RepeatStatement(
                times=self.parse_input(target, block, "TIMES"),
                body=self.parse_stack(target, util.get_substack_first_block_id(block)),
            )
        elif block.opcode == "control_wait_until":
            logger.debug("Wait until block detected.")
            assert block.inputs is not None, (
                "Wait until block has no inputs and therefore no substack or condition."
            )
            return WaitUntilStatement(
                condition=self.parse_input(target, block, "CONDITION")
            )
        elif block.opcode == "control_repeat_until":
            logger.debug("Repeat until block detected.")
            assert block.inputs is not None, (
                "Repeat until block has no inputs and therefore no substack or condition."
            )
            return RepeatUntilStatement(
                condition=self.parse_input(target, block, "CONDITION"),
                substack=self.parse_stack(
                    target, util.get_substack_first_block_id(block)
                ),
            )
        elif block.opcode == "procedures_call":
            logger.debug("Custom block procedure call detected.")
            assert block.mutation is not None, (
                "Custom block procedure call's mutation field is None and therefore the call is invalid"
            )
            # We need to clean here also because the cleaning that happens when parsing the declaration is separate.
            return ProcedureCall(
                util.clean_name(block.mutation["proccode"]),
                self.parse_inputs(target, block),
            )
        else:
            # This is probably always going to result in a BlockCall soooo it's fine
            return TraditionalStatement(self.parse_block(block, target))  # pyright: ignore[reportArgumentType]

    def parse_target_scripts(self, target: ScratchTarget) -> list[TargetScript]:
        """Parse a target's messy blocks list into a clean list of scripts that specify hat block"""
        logger.debug(f"Parsing the scripts of target {target.name}")
        target_scripts: list[TargetScript] = []
        for possible_hat_block in target.blocks.values():
            if possible_hat_block.opcode == "event_whenflagclicked":
                if possible_hat_block.next is None:
                    continue
                body = self.parse_stack(target, possible_hat_block.next)
                target_scripts.append(WhenGreenFlagScript(body=body))
            elif possible_hat_block.opcode == "event_whenkeypressed":
                if possible_hat_block.next is None:
                    continue
                body = self.parse_stack(target, possible_hat_block.next)
                assert possible_hat_block.fields is not None, (
                    "event_whenkeypressed block has no inputs, therefore no key specified"
                )
                target_scripts.append(
                    WhenKeyPressedScript(
                        body=body, key=possible_hat_block.fields["KEY_OPTION"][0]
                    )
                )
            elif possible_hat_block.opcode in [
                "event_whenthisspriteclicked",
                "event_whenstageclicked",
            ]:
                if possible_hat_block.next is None:
                    continue
                body = self.parse_stack(target, possible_hat_block.next)
                target_scripts.append(ClickedScript(body))
            elif possible_hat_block.opcode == "event_whenbroadcastreceived":
                if possible_hat_block.next is None:
                    continue
                body = self.parse_stack(target, possible_hat_block.next)
                assert possible_hat_block.fields is not None, (
                    "event_whenbroadcastreceived hat block has no inputs, therefore no broadcast name specified"
                )
                target_scripts.append(
                    WhenIReceiveBroadcastScript(
                        body=body,
                        broadcast_name=possible_hat_block.fields["BROADCAST_OPTION"][0],
                    )
                )

        return target_scripts

    def parse_custom_block_declarations(
        self, targets: list[ScratchTarget]
    ) -> list[CustomBlockDeclaration]:
        """Scan targets' blocks for custom block declarations, converting them such that they can be turned into go functions."""
        logger.debug("Parsing all targets for custom block declarations.")
        declarations: list[CustomBlockDeclaration] = []
        for target in targets:
            for k, possible_declaration_block in target.blocks.items():
                if possible_declaration_block.opcode == "procedures_definition":
                    assert (
                        possible_declaration_block.next is not None
                        and possible_declaration_block.inputs is not None
                    ), (
                        f"Custom block {k} procedure definition lacks field(s) therefore is invalid"
                    )
                    prototype_block_id: str = str(
                        possible_declaration_block.inputs["custom_block"][1]
                    )
                    prototype_block = target.blocks[prototype_block_id]
                    assert (
                        prototype_block.mutation is not None
                        and prototype_block.inputs is not None
                    ), (
                        f"Custom block {k} procedure definition lacks field(s) therefore is invalid"
                    )
                    custom_block_inputs: list[CustomBlockInput] = []
                    for k, prototype_input in prototype_block.inputs.items():
                        input_block = target.blocks[prototype_input[1]]
                        assert input_block.fields is not None, (
                            "prototype block does not have a fields attribute"
                        )
                        custom_block_inputs.append(
                            CustomBlockInput(
                                name=input_block.fields["VALUE"][0],
                                type=(
                                    ValueType.SCRATCH_VALUE
                                    if input_block.opcode
                                    == "argument_reporter_string_number"
                                    else ValueType.BOOLEAN
                                ),
                            )
                        )
                    declarations.append(
                        CustomBlockDeclaration(
                            proc_code=util.clean_name(
                                prototype_block.mutation["proccode"]
                            ),
                            warp=(
                                True
                                if prototype_block.mutation["warp"] == "true"
                                else False
                            ),
                            body=self.parse_stack(
                                target, possible_declaration_block.next
                            ),
                            inputs=custom_block_inputs,
                        )
                    )
        return declarations
